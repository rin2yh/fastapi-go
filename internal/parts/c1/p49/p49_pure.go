//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p48"
	"unsafe"
)

func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bp + 51257
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bp + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bp + 107070
	j3 = m.G16
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_Format(m, j4, bp+106450, b+240)
	a = m.M
f:
	dI = m.G1
	Fn780(m, dI+51230, 1388, dI+2244)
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
	Fn780(m, jL+51230, ah, jL+2244)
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
	ar = Fn948(m, s, aL, aL)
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
	kM = m.G26
	if K == kM {
		goto al
	}
	kN = m.G14
	if K == kN {
		goto al
	}
	kO = m.G5
	if K != kO {
		goto bF
	}
al:
	kP = m.G26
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
	j = Fn772(m, aV, fh, fg)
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
	k0 = m.G13
	if fm == k0 {
		goto bR
	}
	k1 = m.G11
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
	mw = m.G11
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
	mB = m.G26
	if g == mB {
		goto at
	}
	mC = m.G14
	if g == mC {
		goto at
	}
	mD = m.G5
	if g != mD {
		goto bX
	}
at:
	mE = m.G26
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
	d = Fn772(m, aJ, dN, dO)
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
	j6 = m.G20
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
	jX = Fn927(m, l3, l1+l2<<2, b+312, ck, b+296, l2, ci, jW+51257, ck)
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
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bn + 51257
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bn + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn + 107070
	jY = m.G16
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, bn+106450, b+272)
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
	cm = Fn783(m, cl)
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
	kd = m.G20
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
	cp = Fn783(m, co)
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
	i = Fn772(m, aP, ef, eg)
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
	kn = m.G13
	if em == kn {
		goto ci
	}
	ko = m.G11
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
	kF = m.G11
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
	ki = m.G20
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
	cr = Fn783(m, cq)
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
	ky = Fn1035(m)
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
	eG = 29262
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eF + eG
	kz = m.G34
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, eF+55352, b+224)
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
	kr = m.G34
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, kq+106534, b+192)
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
	eu = 29262
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = et + eu
	ku = m.G34
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, et+55352, b+208)
	a = m.M
	t = cs
	u = Y
	goto b
cy:
	eu = 107070
	goto cz
cs:
	eH = 0
	kC = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	kD = Fn1038(m, kC, 2)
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
	eG = 107070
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
	na = Fn1035(m)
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
	jf = 29262
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = je + jf
	nb = m.G34
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, je+55352, b+128)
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
	k = Fn772(m, aZ, f5, f6)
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
	lo = m.G13
	if gc == lo {
		goto cN
	}
	lp = m.G11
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
	kV = m.G20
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
	cE = Fn783(m, cC)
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
	lb = Fn1035(m)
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
	fI = 29262
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH + fI
	lc = m.G34
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, fH+55352, b+176)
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
	k4 = m.G34
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, k3+106534, b+144)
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
	fu = 29262
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft + fu
	k7 = m.G34
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, ft+55352, b+160)
	a = m.M
	cI = cH
	goto C
c3:
	fu = 107070
	goto c4
cX:
	lf = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	lg = Fn1038(m, lf, 2)
	a = m.M
	if 0 <= lg {
		goto c5
	}
	E = w
	F = P
	goto e
cY:
	fI = 107070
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
	lj = m.G20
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
	cO = Fn783(m, cN)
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
	lz = Fn1035(m)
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
	gy = 29262
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx + gy
	lA = m.G34
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, gx+55352, b+80)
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
	ls = m.G34
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_Format(m, lt, lr+106534, b+48)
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
	gk = 29262
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj + gk
	lv = m.G34
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, gj+55352, b+64)
	a = m.M
	A = cQ
	B = e
	C = c
	D = ac
	goto c
dg:
	gk = 107070
	goto dh
da:
	gz = 0
	lD = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	lE = Fn1038(m, lD, 2)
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
	gy = 107070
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
	lI = m.G20
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gT, lJ)
	a = m.M
	if lK == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	gU = Fn783(m, cW)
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
	lU = m.G23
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
	l4 = m.G23
	if az == l4 {
		a4 = bM
		goto l
	}
	goto k
do:
	bP = m.G1
	Fn780(m, bP+51230, 1400, bP+2244)
	a = m.M
	Fn941(m, Z, b+304, b+308, b+300)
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
	l = Fn772(m, a7, ht, hs)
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
	ma = m.G20
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hm, mb)
	a = m.M
	if mc == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	hn = Fn783(m, c9)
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
	mf = m.G13
	if hy == mf {
		goto dI
	}
	mg = m.G11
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
	Fn746(m, e)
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
	Fn746(m, ms)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = di
	mt = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn746(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = di
	mu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn746(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = di
	Fn1040(m, Z, L, ak, N)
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
	mj = m.G34
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+106534, b+96)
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
	hG = 29262
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hF + hG
	mm = m.G34
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, hF+55352, b+112)
	a = m.M
	bS = de
	goto r
dQ:
	hG = 107070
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
	mr = Fn1038(m, mq, 2)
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
	aB = Fn948(m, g, bf, bf)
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
	mH = m.G20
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
	dl = Fn783(m, dk)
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
	o = Fn772(m, bj, iq, ir)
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
	mR = m.G13
	if ix == mR {
		goto d3
	}
	mS = m.G11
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
	m8 = Fn1026(m, d, aE)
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
	mM = m.G20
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
	dn = Fn783(m, dm)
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
	m2 = Fn1035(m)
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
	iS = 29262
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iR + iS
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, iR+55352, b+32)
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
	mV = m.G34
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+106534, b)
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
	iF = 29262
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iE + iF
	mY = m.G34
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, iE+55352, b+16)
	a = m.M
	p = dp
	q = ag
	goto a
eh:
	iF = 107070
	goto ei
eb:
	iT = 0
	m6 = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	m7 = Fn1038(m, m6, 2)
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
	iS = 107070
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
	jf = 107070
	goto cC
}
func Fn1151(m *base.Module, l0 int32) int32 {
	a := m.M
	var dh, j8, b, di, dj, j9, b5, ka, aN, dk, dl, kb, kc, kd, dm, b6 int32
	var ab, ke, kf, br, b7, dn, do, dp, dq, aO, at, dr, ds, dt, c, du int32
	var dv, dw, dx, dy, b8, aP, kg, kh, ki, kj, dz, dA, dB, kk, dC, kl int32
	var dD, km, kn, q, aQ, am, dE, ko, b9, kp, aR, dF, dG, kq, kr, ks int32
	var dH, O, kt, dI, ku, dJ, kv, kw, F, dK, dL, kx, ky, bs, ca, dM int32
	var dN, dO, dP, dQ, au, aS, dR, kz, kA, G, dS, dT, dU, dV, cb, kB int32
	var kC, dW, bt, dX, kD, dY, kE, kF, kG, cc, bu, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, aT, ac, kH, cd, an, kI, d7, ce, d8, cf, d9, kJ, ao int32
	var r, s, ea, eb, kK, cg, kL, aU, ec, ed, kM, kN, kO, ch, ci, cj int32
	var ad, kP, kQ, bv, bw, ee, ef, eg, eh, aV, ei, av, ej, j, ek, el int32
	var bx, em, en, eo, kR, kS, ep, eq, by, er, kT, es, bz, et, eu, aW int32
	var kU, kV, kW, kX, ck, ev, ew, kY, kZ, k0, cl, aX, ex, aY, ey, cm int32
	var cn, ez, eA, eB, t, eC, eD, co, k1, cp, ae, aZ, eE, eF, eG, eH int32
	var k2, eI, eJ, k3, k4, k5, k6, k7, eK, eL, k, af, eM, eN, k8, k9 int32
	var eO, bA, eP, la, eQ, lb, lc, ld, cq, bB, eR, eS, le, eT, lf, eU int32
	var lg, lh, z, bC, eV, cr, li, lj, A, eW, cs, eX, eY, eZ, e0, e1 int32
	var lk, ll, ap, e2, ct, e3, e4, e5, cu, lm, e6, ln, e7, lo, lp, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, a0, a1, cv, B, C int32
	var bD, fk, fl, fm, fn, bE, fo, fp, fq, fr, ag, cw, fs, aw, ft, ax int32
	var fu, P, g, fv, lq, cx, lr, a2, fw, fx, ls, lt, lu, fy, Q, lv int32
	var fz, lw, fA, lx, ly, h, fB, fC, fD, lz, lA, lB, lC, fE, lD, fF int32
	var cy, fG, cz, cA, fH, fI, cB, fJ, lE, a3, fK, cC, cD, fL, lF, fM int32
	var cE, ay, lG, lH, lI, bF, cF, fN, cG, fO, lJ, fP, cH, fQ, lK, fR int32
	var a4, cI, lL, bG, fS, fT, lM, lN, bH, fU, fV, fW, fX, fY, fZ, ah int32
	var cJ, f0, lO, f1, lP, lQ, i, f2, lR, cK, lS, a5, f3, f4, lT, lU int32
	var lV, f5, R, lW, f6, lX, f7, lY, lZ, D, f8, f9, l1, az, ga, l2 int32
	var l3, cL, ai, gb, gc, gd, ge, l4, l5, gf, l6, l7, l8, l9, ma, mb int32
	var cM, cN, gg, gh, gi, gj, gk, aA, a6, gl, H, gm, gn, gp, gq, gr int32
	var gs, mc, md, gt, bI, gu, me, gv, mf, mg, mh, gw, bJ, gx, gy, gz int32
	var gA, gB, gC, gD, bK, gE, gF, gG, bL, gH, gI, gJ, bM, gK, gL, gM int32
	var bN, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, I, n, mi, mj int32
	var mk, ml, gY, gZ, cO, g0, d, o, mm, mn, mo, mp, g1, g2, g3, mq int32
	var g4, mr, g5, ms, mt, cP, a7, aq, g6, g7, mu, cQ, mv, a8, g8, g9 int32
	var mw, mx, my, ha, S, mz, hb, mA, hc, mB, mC, T, hd, he, hf, mD int32
	var mE, bO, cR, hg, hh, hi, hj, hk, a9, hl, hm, mF, mG, mH, bP, hn int32
	var ho, hp, hq, U, J, mI, mJ, hr, bQ, hs, mK, ht, mL, mM, mN, cS int32
	var bR, hu, hv, hw, hx, hy, hz, aB, aC, bS, hA, mO, cT, mP, ba, hB int32
	var hC, mQ, mR, mS, hD, cU, bb, bT, hE, hF, hG, hH, hI, hJ, hK, mT int32
	var cV, mU, bc, hL, hM, mV, mW, mX, hN, K, cW, cX, cY, hO, mY, mZ int32
	var m0, bU, cZ, hP, hQ, hR, hS, hT, hU, bd, hV, m1, m2, m3, bV, hW int32
	var hX, c0, hY, hZ, h0, h1, c1, V, m4, m5, h2, bW, h3, m6, h4, m7 int32
	var m8, m9, h5, bX, h6, h7, h8, h9, ia, ib, ic, id, ie, na, nb, nc int32
	var nd, ne, ig, nf, ng, c2, ih, ii, ij, nh, c3, ni, be, ik, il, nj int32
	var nk, nl, im, c4, in, io, aj, nm, nn, bY, c5, ip, iq, ir, is, it int32
	var bf, aD, iu, l, iv, iw, ix, iy, bg, ak, iz, no, np, iA, iB, bh int32
	var iC, nq, iD, c6, iE, iF, bi, nr, ns, nt, nu, c7, iG, iH, nv, nw int32
	var nx, bj, iI, c8, iJ, iK, iL, c9, bk, bl, iM, u, iN, iO, da, ny int32
	var db, aE, bm, iP, iQ, iR, dc, nz, iS, iT, nA, nB, nC, iU, nD, nE int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, p, bn, W, i5, i6, i7 int32
	var i8, i9, nF, nG, ja, bZ, jb, nH, jc, nI, nJ, nK, jd, b0, je, jf int32
	var jg, jh, dd, e, f, ji, jj, jk, jl, jm, jn, de, jo, df, dg, jp int32
	var jq, jr, js, jt, aF, aG, aH, aI, aJ, ju, jv, jw, jx, jy, jz, jA int32
	var jB, b1, jC, jD, jE, jF, jG, jH, ar, as, jI, jJ, jK, jL, jM, jN int32
	var L, v, w, E, x, N, X, y, b2, jO, jP, jQ, jR, b3, jS, jT int32
	var jU, jV, b4, jW, jX, jY, jZ, j0, j1, j2, nL, aK, aL, bo, bp, aM int32
	var j3, Y, Z, aa, j4, j5, al, bq, j6, j7 int32
	_, _, _, _, _, _, _, _, _ = kX, k0, k5, lN, l9, ne, nu, nx, nC
	dh = 0
	j8 = m.G0
	b = j8 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < di {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = di + 1
bA:
	dj = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[12])))
	ka = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j9, b5, ka)
	a = m.M
	if aN == 0 {
		goto bB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dk {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dk + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	ab = aN
bD:
	ke = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kf = m.G32
	if ke == kf {
		goto bE
	}
	aO = ab
	at = 0
	dr = -2147483648
	ds = b + 124
bF:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	c = Fn772(m, aO, ds, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	if at == dt {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	dw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dy
	if c != 0 {
		goto bG
	}
	b8 = dy
al:
	aP = 0
	L = l0
	v = aP
	w = b8
	E = aP
	x = aP
	N = aP
	X = 2794
	y = aP
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b2 == 0 {
		goto v
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jO {
		goto v
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jP
	if jP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
v:
	if x == 0 {
		goto w
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jQ {
		goto w
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jR
	if jR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b3 == 0 {
		goto x
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jS {
		goto x
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jT
	if jT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	if v == 0 {
		goto y
	}
	jU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jU {
		goto y
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jV
	if jV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b4 == 0 {
		goto z
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jW {
		goto z
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jX
	if jX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	if y == 0 {
		goto A
	}
	jY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jY {
		goto A
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jZ
	if jZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if w == 0 {
		goto B
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j0 {
		goto B
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j1
	if j1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	j2 = m.G1
	Fn780(m, j2+43857, X, j2+2244)
	a = m.M
	if E != 0 {
		goto bH
	}
	Y = L
	Z = 0
	aa = N
g:
	if aa == 0 {
		al = Y
		bq = Z
		goto l
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j4 {
		al = Y
		bq = Z
		goto l
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = j5
	if j5 != 0 {
		al = Y
		bq = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	al = Y
	bq = Z
l:
	if al == 0 {
		goto C
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j6 {
		goto C
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j7
	if j7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	m.G0 = b + 144
	return bq
m:
	if 1073741823 < bo {
		Y = aK
		Z = aL
		aa = aM
		goto g
	}
	j3 = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = j3
	if j3 != 0 {
		Y = aK
		Z = aL
		aa = aM
		goto g
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	Y = aK
	Z = aL
	aa = aM
	goto g
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	kg = m.G26
	if l0 == kg {
		goto am
	}
	kh = m.G14
	if l0 == kh {
		goto am
	}
	ki = m.G5
	if l0 != ki {
		goto bI
	}
am:
	kj = m.G26
	dB = base.B2i32(l0 == kj)
bJ:
	if dB != 0 {
		goto bK
	}
	kk = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[13])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if dD == 0 {
		goto bL
	}
	km = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	q = km
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	aQ = 0
	am = 2796
	if q == aQ {
		ar = aQ
		as = am
		goto d
	}
	dE = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[9])))
	kp = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ko, b9, kp)
	a = m.M
	if aR == 0 {
		goto bN
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dF {
		O = aR
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dF + 1
	O = aR
an:
	kt = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[14])))
	ku = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if dJ == 0 {
		goto bO
	}
	kv = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, O, dI)
	a = m.M
	F = kv
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	if F != 0 {
		goto bQ
	}
	jJ = O
	jK = aQ
	jL = am
	jM = 0
bR:
	jN = 0
	L = l0
	v = jJ
	w = jK
	E = c
	x = jN
	N = jN
	X = jL
	y = jM
	goto b
bB:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto ao
	}
	kb = m.G20
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_GivenExceptionMatches(m, dl, kc)
	a = m.M
	if kd != 0 {
		goto bS
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	b8 = dm
	goto al
ao:
	b6 = Fn783(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	if b6 != 0 {
		ab = b6
		goto bD
	}
	b8 = 0
	goto al
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bE:
	br = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dn + 1
bT:
	do = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < do {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = do + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		goto ap
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq
	if dq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	aO = br
	at = b7
	dr = 1
	ds = b + 120
	goto bF
d:
	jI = 0
	jJ = jI
	jK = ar
	jL = as
	jM = jI
	goto bR
bI:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bJ
	}
	ar = dz
	as = 2795
	goto d
bK:
	aT = b + 124
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cd = kH
bV:
	an = *(*int32)(unsafe.Add(a, uint32(cd)))
	if an == 0 {
		goto bW
	}
	kI = m.G5
	if an != kI {
		goto bX
	}
bW:
	d7 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if d7 != 0 {
		cd = d7
		goto bV
	}
	ce = 0
	ao = ce
	r = ce
	s = ce
bY:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ea
	eb = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	cg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[15])))
	kL = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kK, cg, kL)
	a = m.M
	if aU == ea {
		goto bZ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ec {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	ad = aU
b1:
	kP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kQ = m.G32
	if kP == kQ {
		goto b2
	}
	aV = ad
	ei = -2147483647
	av = 0
	ej = aT
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	j = Fn772(m, aV, ej, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	if av == 0 {
		goto D
	}
	ek = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ek {
		goto D
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = el
	if el != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	em = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < em {
		goto aq
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = en
	if en != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aq:
	if j == 0 {
		cl = bx
		goto E
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kR = m.G13
	if eo == kR {
		goto b4
	}
	kS = m.G11
	if eo != kS {
		goto b5
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ep != 2 {
		aW = ep
		goto ar
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < er {
		es = eq
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = er + 1
	kT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	es = kT
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(es)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < et {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = et + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	cm = by
	cn = bz
as:
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	k = cm
	af = cn
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eM {
		goto au
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eN
	if eN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k9 = m.G11
	if k8 != k9 {
		goto b8
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eO <= bA {
		goto av
	}
	if bA <= eO>>1 {
		goto av
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eP + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(la+bA<<2))) = k
n:
	le = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[16])))
	lf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eU == 0 {
		goto ca
	}
	lg = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, k, eT)
	a = m.M
	z = lg
cb:
	bC = 2806
	if z != 0 {
		goto cc
	}
	a0 = 0
	a1 = bC
o:
	cv = 0
	ju = cv
	jv = a0
	jw = cv
	jx = k
	jy = a1
	jz = cv
	jA = af
cd:
	jB = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = ao
	if b1 == 0 {
		goto G
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jC {
		goto G
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jD
	if jD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	jE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jE {
		goto H
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jF
	if jF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if s == 0 {
		goto I
	}
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto I
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	L = jA
	v = ju
	w = jv
	E = c
	x = jw
	N = jx
	X = jy
	y = jz
	goto b
bL:
	kn = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	q = kn
	goto bM
bN:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ce
	}
	kq = m.G20
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, dG, kr)
	a = m.M
	if ks == 0 {
		ar = aQ
		as = am
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	dH = Fn783(m, b9)
	a = m.M
	if dH == 0 {
		ar = aQ
		as = am
		goto d
	}
	O = dH
	goto an
bO:
	kw = m.Env.PyObject_GetAttr(m, O, dI)
	a = m.M
	F = kw
	goto bP
bQ:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		goto aw
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	if dL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	kx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ky = m.G32
	if kx == ky {
		goto cf
	}
	dQ = b + 124
	au = 0
	aS = F
	dR = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kA
	G = Fn772(m, aS, dQ, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	if au == 0 {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto ax
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ax:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	if G == cb {
		ar = cb
		as = am
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kC = m.G11
	if kB != kC {
		goto ch
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dW <= bt {
		goto ay
	}
	if bt <= dW>>1 {
		goto ay
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dX + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bt + 1
	kD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(kD+bt<<2))) = G
p:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d3 {
		goto aA
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d4
	if d4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d5 <= 1073741823 {
		goto cj
	}
	al = l0
	bq = c
	goto l
cf:
	bs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dM {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dM + 1
ck:
	dN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dN + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	dQ = b + 120
	au = ca
	aS = bs
	dR = 2
	goto cg
ch:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	cc = 0
	bu = m.Env.PyObject_VectorcallMethod(m, kG, b+120, int32(-2147483646), cc)
	a = m.M
	if bu == cc {
		ar = cc
		as = am
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dZ {
		goto p
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = d0
	if d0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto p
ay:
	dY = 0
	kE = m.Env.PyList_Append(m, q, G)
	a = m.M
	if kE < dY {
		ar = dY
		as = am
		goto d
	}
	goto p
cj:
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	aK = l0
	aL = c
	bo = d6
	bp = c
	aM = 0
	goto m
bX:
	d8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d8 + 1
cm:
	cf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
cn:
	kJ = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	ao = an
	r = cf
	s = kJ
	goto bY
f:
	ju = aF
	jv = aG
	jw = aH
	jx = 0
	jy = aI
	jz = aJ
	jA = l0
	goto cd
aC:
	aF = jq
	aG = jr
	aH = 0
	aI = js
	aJ = jt
	goto f
K:
	jp = 0
	jq = jp
	jr = df
	js = dg
	jt = jp
	goto aC
aD:
	df = 0
	dg = 2801
	goto K
L:
	jo = 0
	aF = jo
	aG = de
	aH = i
	aI = 2802
	aJ = jo
	goto f
e:
	mi = m.G26
	if n == mi {
		goto aE
	}
	mj = m.G14
	if n == mj {
		goto aE
	}
	mk = m.G5
	if n != mk {
		goto co
	}
aE:
	ml = m.G26
	g0 = base.B2i32(n == ml)
cp:
	if g0 == 0 {
		goto cq
	}
	d = n
	o = I
h:
	mm = m.G26
	if d == mm {
		goto aF
	}
	mn = m.G14
	if d == mn {
		goto aF
	}
	mo = m.G5
	if d != mo {
		goto cr
	}
aF:
	mp = m.G26
	g3 = base.B2i32(d == mp)
cs:
	if g3 == 0 {
		goto ct
	}
	mq = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[13])))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if g5 == 0 {
		goto cu
	}
	ms = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, c, g4)
	a = m.M
	cP = ms
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	a7 = 0
	aq = 2810
	if cP == a7 {
		e = a7
		f = aq
		goto a
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g6
	g7 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[1])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[9])))
	mv = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mu, cQ, mv)
	a = m.M
	if a8 == g6 {
		goto cw
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g8 {
		S = a8
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g8 + 1
	S = a8
aG:
	mz = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[18])))
	mA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if hc == 0 {
		goto cx
	}
	mB = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, S, hb)
	a = m.M
	T = mB
cy:
	if T != 0 {
		goto cz
	}
	hd = 0
	L = d
	v = S
	w = a7
	E = c
	x = hd
	N = o
	X = aq
	y = hd
	goto b
aH:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	I = gW
	n = gX
	goto e
c:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bD == 0 {
		goto M
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fk {
		goto M
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fl
	if fl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
M:
	if B == 0 {
		goto N
	}
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fm {
		goto N
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	if fn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE == 0 {
		goto O
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fo {
		goto O
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fp
	if fp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
O:
	if C == 0 {
		goto P
	}
	fq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fq {
		goto P
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fr
	if fr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	ag = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	if ag != 0 {
		goto cA
	}
	fs = 0
	P = fs
	g = fs
Q:
	fv = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	cx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[9])))
	lr = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lq, cx, lr)
	a = m.M
	if a2 == 0 {
		goto cB
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		Q = a2
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fw + 1
	Q = a2
aI:
	lv = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[10])))
	lw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fA == 0 {
		goto cC
	}
	lx = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, Q, fz)
	a = m.M
	h = lx
cD:
	if h != 0 {
		goto cE
	}
	fB = 0
	jq = Q
	jr = fB
	js = 2801
	jt = fB
	goto aC
bZ:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto aJ
	}
	kM = m.G20
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, ed, kN)
	a = m.M
	if kO != 0 {
		goto cF
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	B = ch
	C = ch
	goto c
aJ:
	ci = Fn783(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = 0
	if ci == cj {
		B = cj
		C = cj
		goto c
	}
	ad = ci
	goto b1
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b2:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ee {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ee + 1
cG:
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ef {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ef + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	eg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	aV = bw
	ei = 2
	av = bv
	ej = b + 120
	goto b3
b5:
	eB = 0
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if t == eB {
		B = eB
		C = bx
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto aL
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	k1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(k1)+112))
	ae = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if ae == co {
		eE = co
		goto cI
	}
	aZ = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	if aZ != 0 {
		goto cJ
	}
	eE = 1
cI:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		goto aM
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	eH = 0
	k2 = Fn1035(m)
	a = m.M
	if k2 != 0 {
		B = eH
		C = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eI = m.G1
	if ae != 0 {
		goto cK
	}
	eJ = 29262
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI + eJ
	k3 = m.G34
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_Format(m, k4, eI+55352, b+112)
	a = m.M
	B = eH
	C = ae
	goto c
cM:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex + 1
cN:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ey = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ey {
		cm = aX
		cn = aY
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ey + 1
	cm = aX
	cn = aY
	goto as
E:
	B = 0
	C = cl
	goto c
ar:
	if aW < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	kU = m.G1
	kV = m.G34
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, kU+106534, b+80)
	a = m.M
	B = 0
	C = bx
	goto c
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eu == 2 {
		goto cM
	}
	aW = eu
	goto ar
cO:
	ck = 0
	if aW < ck {
		cl = ck
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	ev = m.G1
	if aW == 1 {
		goto cP
	}
	ew = 29262
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ev + ew
	kY = m.G34
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, ev+55352, b+96)
	a = m.M
	cl = ck
	goto E
cP:
	ew = 107070
	goto cQ
cJ:
	k6 = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	k7 = Fn1038(m, k6, 2)
	a = m.M
	if 0 <= k7 {
		goto cR
	}
	B = t
	C = ae
	goto c
cK:
	eJ = 107070
	goto cL
cR:
	eK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eK {
		k = ae
		af = aZ
		goto F
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eL
	if eL != 0 {
		k = ae
		af = aZ
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = ae
	af = aZ
	goto F
aN:
	a0 = fj
	a1 = 2805
	goto o
b8:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	cq = 0
	bB = m.Env.PyObject_VectorcallMethod(m, ld, b+120, int32(-2147483646), cq)
	a = m.M
	if bB == cq {
		fj = cq
		goto aN
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eS
	if eS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto n
av:
	eQ = 0
	lb = m.Env.PyList_Append(m, c, k)
	a = m.M
	if eQ <= lb {
		goto n
	}
	fj = eQ
	goto aN
ca:
	lh = m.Env.PyObject_GetAttr(m, k, eT)
	a = m.M
	z = lh
	goto cb
cc:
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eV + 1
cS:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	A = m.Env.PyObject_VectorcallMethod(m, lj, b+120, int32(-2147483647), cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eW {
		goto R
	}
	cs = eW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		eY = cs
		goto cT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eX {
		goto R
	}
	eY = eX
cT:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	if A == 0 {
		a0 = cr
		a1 = bC
		goto o
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e0 + 1
cU:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	ap = m.Env.PyObject_VectorcallMethod(m, ll, b+120, int32(-2147483647), e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if e2 < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
S:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	if ap == cu {
		a0 = cu
		a1 = bC
		goto o
	}
	lm = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[21])))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(ln)+76))
	if e7 == 0 {
		goto cW
	}
	lo = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, c, e6, ap)
	a = m.M
	e8 = lo
cX:
	e9 = 0
	if e8 < e9 {
		a0 = e9
		a1 = bC
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fa {
		goto aO
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fb
	if fb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aO:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if r == fc {
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fd {
		goto T
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fe
	if fe != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if ao == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ff {
		goto U
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fg
	if fg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	if s == 0 {
		I = k
		n = af
		goto e
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		I = k
		n = af
		goto e
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi == 0 {
		gW = k
		gX = af
		goto aH
	}
	I = k
	n = af
	goto e
cV:
	ct = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e4 = ct
cZ:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto S
cY:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e3 {
		goto S
	}
	e4 = e3
	goto cZ
cW:
	lp = m.Env.PyObject_SetAttr(m, c, e6, ap)
	a = m.M
	e8 = lp
	goto cX
cA:
	aw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ft + 1
c0:
	ax = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	if ax == 0 {
		P = 0
		g = aw
		goto Q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fu {
		P = ax
		g = aw
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fu + 1
	P = ax
	g = aw
	goto Q
cB:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto c1
	}
	ls = m.G20
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fx, lt)
	a = m.M
	if lu == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fy = Fn783(m, cx)
	a = m.M
	if fy == 0 {
		goto aD
	}
	Q = fy
	goto aI
cC:
	ly = m.Env.PyObject_GetAttr(m, Q, fz)
	a = m.M
	h = ly
	goto cD
cE:
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	if g == h {
		bG = 1
		goto V
	}
	lz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto W
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if lB&64 == 0 {
		goto W
	}
	lC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lC)+84))
	if -1 < fE {
		goto aQ
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if lD&64 == 0 {
		goto aQ
	}
	fF = 1
	if g == h {
		a3 = fF
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cy == 0 {
		goto c2
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= fG {
		goto c3
	}
	fK = 0
c4:
	bG = fK
V:
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	if ag == 0 {
		goto aS
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if lM == P {
		goto aS
	}
	lN = m.Env.PyException_SetTraceback(m, ag, P)
	a = m.M
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = ag
	if bH == 0 {
		goto X
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fU {
		goto X
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fV
	if fV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
X:
	if g == 0 {
		goto Y
	}
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fW {
		goto Y
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fX
	if fX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if P == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	if bG != 0 {
		goto c5
	}
	df = ah
	dg = 2800
	goto K
W:
	lL = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bG = lL
	goto V
aQ:
	if fE&67108864 == 0 {
		goto W
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cC {
		goto c6
	}
	cI = 0
aT:
	bG = cI
	goto V
i:
	fK = a3
	goto c4
c2:
	cB = g
c7:
	if cB == 0 {
		goto c8
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if fJ != h {
		cB = fJ
		goto c7
	}
	a3 = fF
	goto i
c3:
	cz = cy + 16
	cA = fG + -1
c9:
	fH = *(*int32)(unsafe.Add(a, uint32(cz)))
	fI = base.B2i32(fH == h)
	if fH == h {
		a3 = fI
		goto i
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto c9
	}
	a3 = fI
	goto i
c8:
	lE = m.G23
	a3 = base.B2i32(h == lE)
	goto i
c6:
	cD = h + 16
	fL = cC
da:
	lF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if g == lF {
		goto db
	}
	fM = fL + -1
	if fM != 0 {
		cD = cD + 4
		fL = fM
		goto da
	}
	cE = 0
dc:
	ay = *(*int32)(unsafe.Add(a, uint32(h+16+cE<<2)))
	lG = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+84))
	if -1 < lH {
		goto j
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if lI&64 == 0 {
		goto j
	}
	bF = 1
	if g == ay {
		a4 = bF
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cF == 0 {
		goto dd
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if fN < 1 {
		goto j
	}
	cG = cF + 16
	fO = fN
de:
	lJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if lJ == ay {
		a4 = bF
		goto k
	}
	fP = fO + -1
	if fP == 0 {
		goto j
	}
	cG = cG + 4
	fO = fP
	goto de
db:
	cI = 1
	goto aT
k:
	cI = a4
	goto aT
df:
	a4 = 0
	goto k
j:
	fR = cE + 1
	if fR != cC {
		cE = fR
		goto dc
	}
	goto df
dd:
	cH = g
dg:
	if cH == 0 {
		goto dh
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if fQ != ay {
		cH = fQ
		goto dg
	}
	a4 = bF
	goto k
dh:
	lK = m.G23
	if ay == lK {
		a4 = bF
		goto k
	}
	goto j
c5:
	cJ = m.G1
	Fn780(m, cJ+43857, 2800, cJ+2244)
	a = m.M
	Fn941(m, ac, b+140, b+132, b+136)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[13])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if f1 == 0 {
		goto di
	}
	lP = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, c, f0)
	a = m.M
	i = lP
dj:
	if i != 0 {
		goto dk
	}
	df = ah
	dg = 2802
	goto K
di:
	lQ = m.Env.PyObject_GetAttr(m, c, f0)
	a = m.M
	i = lQ
	goto dj
dk:
	f2 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[1])))
	cK = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[9])))
	lS = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lR, cK, lS)
	a = m.M
	if a5 == 0 {
		goto dl
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f3 {
		R = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = f3 + 1
	R = a5
aU:
	lW = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[18])))
	lX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if f7 == 0 {
		goto dm
	}
	lY = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, R, f6)
	a = m.M
	D = lY
dn:
	if D != 0 {
		goto do
	}
	aF = 0
	aG = ah
	aH = i
	aI = 2802
	aJ = R
	goto f
dl:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto dp
	}
	lT = m.G20
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, f4, lU)
	a = m.M
	if lV == 0 {
		de = ah
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	f5 = Fn783(m, cK)
	a = m.M
	if f5 == 0 {
		de = ah
		goto L
	}
	R = f5
	goto aU
dm:
	lZ = m.Env.PyObject_GetAttr(m, R, f6)
	a = m.M
	D = lZ
	goto dn
do:
	f8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f8 {
		goto aV
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	l1 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[22])))
	ga = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ga {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ga + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	cL = 0
	ai = m.Env.PyObject_VectorcallMethod(m, l3, b+120, int32(-2147483646), cL)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	gd = 2803
	if ai == 0 {
		aF = cL
		aG = D
		aH = i
		aI = gd
		aJ = 0
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	l4 = m.G33
	if ge == l4 {
		goto dr
	}
	l5 = m.G5
	if ai != l5 {
		gf = m.G1
		l6 = *(*int32)(unsafe.Add(a, uint32(ge)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
		l7 = m.G16
		l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
		l9 = m.Env.PyErr_Format(m, l8, gf+29027, b+64)
		a = m.M
		aF = cL
		aG = D
		aH = i
		aI = gd
		aJ = ai
		goto f
	}
dr:
	ma = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mb = m.G32
	if ma == mb {
		goto ds
	}
	gk = -2147483647
	aA = 0
	a6 = D
	gl = aT
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	H = Fn772(m, a6, gl, gk)
	a = m.M
	if aA == 0 {
		goto aa
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gm {
		goto aa
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gn
	if gn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto aX
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gq
	if gq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	gr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gr {
		goto aY
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gs
	if gs != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aY:
	if H != 0 {
		goto du
	}
	de = 0
	goto L
ds:
	cM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gg {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gg + 1
dv:
	gh = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gh {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gh + 1
dw:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gi {
		goto aZ
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gj
	if gj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	gk = 2
	aA = cN
	a6 = cM
	gl = b + 120
	goto dt
du:
	mc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	md = m.G11
	if mc != md {
		goto dx
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gt <= bI {
		goto a0
	}
	if bI <= gt>>1 {
		goto a0
	}
	gu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gu {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = gu + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bI + 1
	me = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(me+bI<<2))) = H
q:
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto a1
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto a2
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK == 0 {
		goto ab
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gE {
		goto ab
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gF
	if gF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ab:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gG
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bL == gG {
		goto ac
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gH {
		goto ac
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gI
	if gI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ac:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gJ
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM == gJ {
		goto ad
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gK {
		goto ad
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gL
	if gL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ad:
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = ao
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gN
	if bN == gN {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ae:
	if r == 0 {
		goto af
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gQ {
		goto af
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gR
	if gR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	gS = 0
	if s != 0 {
		goto dz
	}
	I = gS
	n = l0
	goto e
dA:
	gy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gy {
		goto q
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gz
	if gz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto q
a3:
	aF = H
	aG = gx
	aH = i
	aI = 2802
	aJ = 0
	goto f
dx:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	gw = 0
	bJ = m.Env.PyObject_VectorcallMethod(m, mh, b+120, int32(-2147483646), gw)
	a = m.M
	if bJ != 0 {
		goto dA
	}
	gx = gw
	goto a3
a0:
	gv = 0
	mf = m.Env.PyList_Append(m, i, H)
	a = m.M
	if mf < gv {
		gx = gv
		goto a3
	}
	goto q
dz:
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(gT <= 1073741823) {
		I = gS
		n = l0
		goto e
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	gV = 0
	if gU != 0 {
		I = gV
		n = l0
		goto e
	}
	gW = gV
	gX = l0
	goto aH
co:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if gY <= gZ {
		g0 = gZ
		goto cp
	}
	cO = 0
	L = n
	v = cO
	w = gY
	E = c
	x = cO
	N = I
	X = 2807
	y = cO
	goto b
cq:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	if jm <= 1073741823 {
		goto dB
	}
	Y = n
	Z = c
	aa = I
	goto g
a4:
	jl = 0
	L = d
	v = jl
	w = ji
	E = c
	x = jl
	N = o
	X = jj
	y = jk
	goto b
a:
	ji = e
	jj = f
	jk = 0
	goto a4
dC:
	e = bT
	f = 2813
	goto a
cr:
	g1 = 0
	g2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if g1 <= g2 {
		g3 = g2
		goto cs
	}
	e = g1
	f = 2809
	goto a
a5:
	goto dC
a6:
	nm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nn = m.G32
	if nm == nn {
		goto dD
	}
	it = -2147483647
	bf = aj
	aD = 0
	iu = aT
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	l = Fn772(m, bf, iu, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	if aD == 0 {
		goto ag
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iv {
		goto ag
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iw
	if iw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto a7
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iy
	if iy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a7:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	ak = 2816
	if l == bg {
		e = bg
		f = ak
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	no = m.G13
	if iz == no {
		goto dF
	}
	np = m.G11
	if iz != np {
		goto dG
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iA != 2 {
		bi = iA
		goto a8
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iC {
		iD = iB
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iC + 1
	nq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iD = nq
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	c6 = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if iE <= 1073741823 {
		iK = bh
		iL = iE
		c9 = c6
		goto a9
	}
	bk = bh
	bl = c6
ba:
	iM = *(*int32)(unsafe.Add(a, uint32(l)))
	if iM <= 1073741823 {
		goto dI
	}
	p = bk
	bn = b + 136
	W = bl
r:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = i5
	if o == i5 {
		goto ah
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i6 {
		goto ah
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i7
	if i7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i8 {
		goto bb
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i9
	if i9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G11
	if nF != nG {
		goto dJ
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ja <= bZ {
		goto bc
	}
	if bZ <= ja>>1 {
		goto bc
	}
	jb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jb {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jb + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bZ + 1
	nH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nH+bZ<<2))) = p
dL:
	d = W
	o = p
	goto h
ct:
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if in <= 1073741823 {
		goto dM
	}
	Y = d
	Z = c
	aa = o
	goto g
cu:
	mt = m.Env.PyObject_GetAttr(m, c, g4)
	a = m.M
	cP = mt
	goto cv
cw:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dN
	}
	mw = m.G20
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, g9, mx)
	a = m.M
	if my == 0 {
		e = a7
		f = aq
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	ha = Fn783(m, cQ)
	a = m.M
	if ha == 0 {
		e = a7
		f = aq
		goto a
	}
	S = ha
	goto aG
cx:
	mC = m.Env.PyObject_GetAttr(m, S, hb)
	a = m.M
	T = mC
	goto cy
cz:
	he = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	mD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mE = m.G32
	if mD == mE {
		goto dO
	}
	hk = 0
	a9 = T
	hl = -2147483647
	hm = aT
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hk
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mG
	mH = Fn772(m, a9, hm, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mH
	bP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bP == 0 {
		goto ai
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hn {
		goto ai
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ho
	if ho != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hp {
		goto be
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hq
	if hq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
be:
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if U != 0 {
		goto dQ
	}
	e = 0
	f = aq
	goto a
dO:
	bO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	cR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hg {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg + 1
dR:
	hh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hh {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hh + 1
dS:
	hi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	hk = bO
	a9 = cR
	hl = 2
	hm = b + 120
	goto dP
dQ:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	mI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mJ = m.G11
	if mI != mJ {
		goto dT
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hr <= bQ {
		goto bg
	}
	if bQ <= hr>>1 {
		goto bg
	}
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hs {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hs + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bQ + 1
	mK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(mK+bQ<<2))) = U
s:
	hw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hw {
		goto bh
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hx
	if hx != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hy {
		goto bi
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hz
	if hz != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bi:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = Fn948(m, d, aB, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	bS = 2812
	if aC == aB {
		e = aB
		f = bS
		goto a
	}
	hA = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	cT = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[25])))
	mP = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mO, cT, mP)
	a = m.M
	if ba == 0 {
		goto dV
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hB {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hB + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = ba
dX:
	bT = 0
	hE = m.Env.PySequence_Contains(m, bb, aC)
	a = m.M
	if hE < bT {
		e = bT
		f = bS
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hH {
		goto bk
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hI
	if hI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if hE != 1 {
		goto dY
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hJ
	hK = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[1])))
	cV = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[26])))
	mU = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, mT, cV, mU)
	a = m.M
	if bc == hJ {
		goto dZ
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hL {
		K = bc
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hL + 1
	K = bc
bl:
	cW = 0
	cX = Fn948(m, d, cW, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cX
	cY = 2813
	if cX != 0 {
		goto d0
	}
	hO = 0
	L = d
	v = hO
	w = cW
	E = c
	x = K
	N = o
	X = cY
	y = hO
	goto b
dT:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	cS = 0
	bR = m.Env.PyObject_VectorcallMethod(m, mN, b+120, int32(-2147483646), cS)
	a = m.M
	if bR == cS {
		e = cS
		f = aq
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hu {
		goto s
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hv
	if hv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto s
bg:
	ht = 0
	mL = m.Env.PyList_Append(m, J, U)
	a = m.M
	if mL < ht {
		e = ht
		f = aq
		goto a
	}
	goto s
dV:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto bm
	}
	mQ = m.G20
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_GivenExceptionMatches(m, hC, mR)
	a = m.M
	if mS != 0 {
		goto d1
	}
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hD
	e = hD
	f = bS
	goto a
bm:
	cU = Fn783(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	if cU == 0 {
		e = aB
		f = bS
		goto a
	}
	bb = cU
	goto dX
d1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dY:
	ij = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[27])))
	ni = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, nh, c3, ni)
	a = m.M
	if be == 0 {
		goto d2
	}
	ik = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ik {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ik + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	aj = be
	goto a6
dZ:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto d4
	}
	mV = m.G20
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_GivenExceptionMatches(m, hM, mW)
	a = m.M
	if mX == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	hN = Fn783(m, cV)
	a = m.M
	if hN == 0 {
		goto a5
	}
	K = hN
	goto bl
d0:
	mY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mZ = m.G32
	if mY == mZ {
		goto d5
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hT = m0
	hU = -2147483646
	bd = K
	hV = aT
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = m2
	m3 = Fn772(m, bd, hV, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = m3
	bV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bV == 0 {
		goto aj
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hW {
		goto aj
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hX
	if hX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hY = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hY {
		goto bn
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hZ
	if hZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h0 {
		goto bo
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = h1
	if h1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bo:
	c1 = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if V == c1 {
		e = c1
		f = cY
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m5 = m.G11
	if m4 != m5 {
		goto d7
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h2 <= bW {
		goto bp
	}
	if bW <= h2>>1 {
		goto bp
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h3 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = h3 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(m6+bW<<2))) = V
t:
	h9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h9 {
		goto bq
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ia
	if ia != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bq:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+56))
	if id == ib {
		goto d9
	}
	ie = *(*int32)(unsafe.Add(a, uint32(id)+4))
	if ie != 0 {
		goto ea
	}
d9:
	na = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = na
	nb = m.G1
	nc = m.G16
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, nb+71406, b)
	a = m.M
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ig
	e = ig
	f = 2814
	goto a
d5:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hP {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hP + 1
eb:
	hQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hQ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hQ + 1
ec:
	hR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hR {
		goto br
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hS
	if hS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
br:
	hT = bU
	hU = 3
	bd = cZ
	hV = b + 120
	goto d6
ed:
	h7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h7 {
		goto t
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h8
	if h8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto t
bs:
	ji = 0
	jj = cY
	jk = h6
	goto a4
d7:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	h5 = 0
	bX = m.Env.PyObject_VectorcallMethod(m, m9, b+120, int32(-2147483646), h5)
	a = m.M
	if bX != 0 {
		goto ed
	}
	h6 = h5
	goto bs
bp:
	h4 = 0
	m7 = m.Env.PyList_Append(m, c, V)
	a = m.M
	if m7 < h4 {
		h6 = h4
		goto bs
	}
	goto t
ea:
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[29])))
	c2 = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, d, ng)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	if c2 == 0 {
		e = c1
		f = 2814
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto bt
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ii
	if ii != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d = c2
	goto h
d2:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bu
	}
	nj = m.G20
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, il, nk)
	a = m.M
	if nl != 0 {
		goto ee
	}
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = im
	e = im
	f = 2816
	goto a
bu:
	c4 = Fn783(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c4
	if c4 != 0 {
		aj = c4
		goto a6
	}
	e = bT
	f = 2816
	goto a
ee:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dM:
	io = in + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = io
	aK = d
	aL = c
	bo = io
	bp = c
	aM = o
	goto m
dD:
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ip {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ip + 1
ef:
	iq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iq {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iq + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	ir = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ir {
		goto bv
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = is
	if is != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bv:
	it = 2
	bf = bY
	aD = c5
	iu = b + 120
	goto dE
bw:
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
	p = i2
	bn = i3
	W = i4
	goto r
dI:
	iZ = iM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iZ
	i0 = b + 136
	if iZ != 0 {
		p = bk
		bn = i0
		W = bl
		goto r
	}
	i1 = l
	i2 = bk
	i3 = i0
	i4 = bl
	goto bw
dG:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	if u == 0 {
		e = bg
		f = ak
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iN {
		goto bx
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iO
	if iO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bx:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	ny = *(*int32)(unsafe.Add(a, uint32(u)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ny)+112))
	aE = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	if aE == da {
		iP = da
		goto eh
	}
	bm = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bm != 0 {
		goto ei
	}
	iP = 1
eh:
	iQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iQ {
		goto by
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iR
	if iR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
by:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
	nz = Fn1035(m)
	a = m.M
	if nz != 0 {
		e = dc
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iP
	iS = m.G1
	if aE != 0 {
		goto ej
	}
	iT = 29262
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iS + iT
	nA = m.G34
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, iS+55352, b+48)
	a = m.M
	e = dc
	f = ak
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(c9))) = iL + 1
	bk = iK
	bl = c9
	goto ba
el:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	iI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iI {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iI + 1
em:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741824 <= iJ {
		bk = bj
		bl = c8
		goto ba
	}
	iK = bj
	iL = iJ
	c9 = c8
	goto a9
a8:
	if bi < 3 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	nr = m.G1
	ns = m.G34
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, nr+106534, b+16)
	a = m.M
	e = bg
	f = ak
	goto a
dF:
	iF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iF == 2 {
		goto el
	}
	bi = iF
	goto a8
en:
	c7 = 0
	if bi < c7 {
		e = c7
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	iG = m.G1
	if bi == 1 {
		goto eo
	}
	iH = 29262
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iG + iH
	nv = m.G34
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, iG+55352, b+32)
	a = m.M
	e = c7
	f = ak
	goto a
eo:
	iH = 107070
	goto ep
ei:
	iU = 0
	nD = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	nE = Fn1038(m, nD, 2)
	a = m.M
	if iU <= nE {
		goto eq
	}
	iV = 0
	L = d
	v = iV
	w = iU
	E = c
	x = bm
	N = o
	X = ak
	y = iV
	goto b
ej:
	iT = 107070
	goto ek
eq:
	iW = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(iW <= 1073741823) {
		p = aE
		bn = b + 132
		W = bm
		goto r
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iX
	iY = b + 132
	if iX == 0 {
		i1 = u
		i2 = aE
		i3 = iY
		i4 = bm
		goto bw
	}
	p = aE
	bn = iY
	W = bm
	goto r
bz:
	dd = 0
	L = W
	v = dd
	w = jg
	E = c
	x = dd
	N = p
	X = jh
	y = dd
	goto b
dJ:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	jd = 0
	b0 = m.Env.PyObject_VectorcallMethod(m, nK, b+120, int32(-2147483646), jd)
	a = m.M
	if b0 != 0 {
		goto er
	}
	jg = jd
	jh = 2817
	goto bz
bc:
	jc = 0
	nI = m.Env.PyList_Append(m, c, p)
	a = m.M
	if jc <= nI {
		d = W
		o = p
		goto h
	}
	jg = jc
	jh = 2817
	goto bz
er:
	je = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < je {
		d = W
		o = p
		goto h
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jf
	if jf != 0 {
		d = W
		o = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto dL
dB:
	jn = jm + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jn
	aK = n
	aL = c
	bo = jn
	bp = c
	aM = I
	goto m
bH:
	nL = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = L
	aL = 0
	bo = nL
	bp = E
	aM = N
	goto m
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k3, b, eq, k4, er, c7, c8, es, c9, et, k5, k6, eu, b8, ev, da int32
	var k7, b9, k8, k9, la, ca, ew, ex, cb, ey, db, dc, ez, cc, eA, i int32
	var d, eB, aj, ak, lb, dd, al, lc, eC, de, aG, ld, eD, eE, eF, le int32
	var lf, lg, cd, eG, eH, eI, eJ, df, eK, lh, aH, J, K, li, lj, eL int32
	var eM, lk, ll, ce, eN, eO, eP, eQ, eR, lm, eS, ln, lo, dg, lp, lq int32
	var eT, lr, eU, ls, lt, lu, lv, a7, eV, eW, eX, eY, u, eZ, e0, e1 int32
	var e2, e3, e4, e5, cf, lw, lx, j, e6, e7, e8, e9, fa, ly, dh, lz int32
	var a8, fb, fc, lA, lB, lC, fd, am, fe, ff, fg, fh, fi, lD, di, lE int32
	var a9, fj, fk, lF, lG, lH, fl, G, fm, fn, fo, fp, lI, lJ, lK, lL int32
	var aI, fq, fr, fs, ft, dj, an, lM, dk, ao, lN, fu, dl, fv, dm, fw int32
	var lO, ap, v, w, fx, lP, dn, lQ, ba, fy, fz, lR, lS, lT, fA, H int32
	var lU, fB, lV, fC, lW, lX, L, cg, fD, lY, lZ, do, dp, fE, fF, fG int32
	var fH, bb, fI, aJ, fJ, N, fK, fL, fM, fN, l4, fO, l5, fP, l6, l7 int32
	var I, ch, fQ, fR, l8, dq, l9, bc, fS, fT, ma, mb, mc, fU, O, md int32
	var fV, me, fW, mf, mg, P, fX, fY, fZ, mh, mi, dr, ds, f0, f1, f2 int32
	var f3, f4, aK, bd, f5, be, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, bf, mj, ci, cj, aq, X, mk, gl, ml, mm, mn int32
	var mo, mp, dt, gm, du, gn, mq, gp, dv, gq, mr, ms, dw, gr, mt, ck int32
	var gs, cl, gt, gu, gv, cm, gw, gx, gy, gz, gA, gB, gC, gD, dx, dy int32
	var dz, c, e, mu, gE, mv, gF, mw, mx, gG, dA, gH, my, dB, mz, bg int32
	var gI, gJ, mA, mB, mC, gK, Q, mD, gL, mE, gM, mF, mG, x, gN, gO int32
	var gP, mH, gQ, mI, gR, mJ, mK, R, gS, mL, dC, mM, bh, gT, gU, mN int32
	var mO, mP, gV, bi, gW, mQ, dD, mR, bj, gX, gY, mS, mT, mU, gZ, cn int32
	var Y, mV, g0, mW, mX, mY, mZ, dE, dF, g1, g2, g3, g4, bk, g5, aL int32
	var g6, k, g7, g8, g9, ha, hb, hc, hd, he, hf, m0, m1, hg, hh, co int32
	var hi, m2, dG, cp, hj, m3, hk, dH, hl, hm, bl, m4, m5, m6, m7, dI int32
	var hn, ho, hp, m8, m9, na, cq, hq, cr, hr, dJ, hs, dK, ht, hu, hv int32
	var bm, bn, bo, hw, hx, y, hy, hz, nb, nc, cs, aM, hA, nd, aN, ne int32
	var bp, hB, nf, ng, hC, hD, hE, hF, hG, hH, hI, t, f, g, nh, ni int32
	var nj, nk, hJ, hK, nl, hL, nm, hM, nn, no, bq, hN, hO, h, np, hP int32
	var nq, hQ, nr, ns, hR, nt, hS, nu, hT, nv, nw, hU, nx, ny, Z, nz int32
	var hV, nA, hW, nB, nC, S, hX, hY, nD, nE, dL, dM, hZ, h0, h1, h2 int32
	var dN, br, h3, h4, ar, h5, h6, nF, h7, nG, h8, nH, nI, h9, ia, ib int32
	var nJ, nK, aa, nL, ic, nM, id, nN, nO, B, ie, ig, nP, ih, nQ, ii int32
	var nR, nS, as, nT, ij, nU, ik, nV, nW, aO, dO, nX, nY, dP, dQ, il int32
	var im, in, io, ip, bs, iq, dR, at, ir, is, it, iu, iv, iw, nZ, ix int32
	var n0, iy, n1, n2, iz, iA, iB, n3, n4, ab, n5, iC, n6, iD, n7, n8 int32
	var C, dS, iE, iF, n9, iG, oa, iH, ob, oc, au, od, iI, oe, iJ, of int32
	var og, aP, iK, oh, oi, dT, dU, iL, iM, iN, iO, bt, iP, dV, iQ, av int32
	var iR, iS, iT, iU, iV, iW, oj, iX, ok, iY, ol, om, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, ct, dW, dX, dY, i7, i8, on, oo, op, oq, or, cu int32
	var dZ, d0, i9, aQ, aR, aS, aT, aU, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, d1, jr, aV, aW, aX, js, cv int32
	var jt, ju, jv, jw, jx, jy, jz, bu, jA, jB, jC, jD, jE, jF, aY, cw int32
	var cx, cy, d2, d3, d4, d5, d6, jG, d7, jH, os, jI, aw, ac, ot, jJ int32
	var ou, ov, ow, ox, oy, d8, jK, jL, d9, oz, jM, ea, jN, oA, oB, eb int32
	var jO, z, jP, jQ, oC, jR, A, jS, D, jT, jU, jV, jW, bv, jX, jY int32
	var jZ, j0, E, T, F, j1, j2, j3, oD, ec, oE, bw, j4, j5, oF, oG int32
	var oH, j6, U, oI, j7, oJ, j8, oK, oL, V, bx, j9, ka, oM, oN, ed int32
	var ee, kb, kc, kd, ke, by, kf, kg, aZ, bz, kh, ki, kj, kk, bA, kl int32
	var km, ef, ad, ae, af, ag, ah, kn, cz, ko, kp, kq, kr, ks, kt, W int32
	var cA, cB, cC, cD, cE, cF, cG, a0, cH, cI, ku, kv, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, bB, cJ, a1, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, kw, kx, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, ky, kz, bN, bO, bP int32
	var bQ, bR, bS, ax, bT, bU, bV, kA, kB, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, kC, kD, ay, az, aA, aB, aC, aD, aE, aF, kE, kF, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, l, n, o, p, q, r, s, kO, b5, a2 int32
	var a3, ai, a4, a5, a6, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, c5 int32
	var kZ, k0, c6, k1, k2, b6, b7 int32
	var oO int64
	_, _, _, _, _, _ = la, ld, lg, m7, na, or
	k3 = m.G0
	b = k3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	eq = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k4
	oO = *(*int64)(unsafe.Add(a, uint32(eq)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oO
	er = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 < 0 {
		goto p
	}
	if c7 == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 86927
	ld = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bx
	}
	eD = aG + 7868
by:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	if l2 < 1 {
		goto bz
	}
	eE = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	if l2 < 1 {
		goto bB
	}
	eF = aG + 29262
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	le = m.G16
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, aG+106450, b)
	a = m.M
h:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cd == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
q:
	eI = m.G1
	Fn1541(m, eI+83137, 239, eI+1088)
	a = m.M
	b6 = 0
	b7 = b
i:
	m.G0 = b7 + 128
	return b6
ae:
	li = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li)+87)))
	if lj&16 == 0 {
		goto bD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eL + 1
bE:
	eM = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ce = m.Env.PyObject_VectorcallMethod(m, ll, b+112, int32(-2147483646), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto af
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ce != 0 {
		goto bF
	}
	d7 = 246
bG:
	jH = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	os = m.G56
	jI = 0
	if jH == jI {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(os)))
	if aw == ac {
		goto r
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if jJ&67108864 == 0 {
		goto bH
	}
	ou = Fn1605(m, aw, ac)
	a = m.M
	eb = ou
ag:
	if eb == 0 {
		goto j
	}
r:
	jO = m.G1
	Fn1541(m, jO+83137, d7, jO+1088)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = jP
	if z != 0 {
		goto bI
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	oC = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR
	E = jR
	T = oC
	F = jP
f:
	if T == 0 {
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j1 {
		goto s
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j2
	if j2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	j3 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[34])))
	ec = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[35])))
	oE = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oD, ec, oE)
	a = m.M
	if bw == 0 {
		goto bJ
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j4 {
		U = bw
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = j4 + 1
	U = bw
ah:
	oI = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[36])))
	oJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(oJ)+72))
	if j8 == 0 {
		goto bK
	}
	oK = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, U, j7)
	a = m.M
	V = oK
bL:
	bx = 250
	if V == 0 {
		ad = z
		ae = E
		af = F
		ag = U
		ah = bx
		goto d
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j9 {
		goto ai
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ka
	if ka != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	oM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oN = m.G32
	if oM == oN {
		goto bM
	}
	by = V
	kf = -2147483647
	kg = aj
	aZ = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	bz = Fn1568(m, by, kg, kf)
	a = m.M
	if aZ == 0 {
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kh {
		goto t
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ki
	if ki != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	kj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kj {
		goto aj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kk
	if kk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	bA = 0
	if bz == bA {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	Fn1590(m, bz)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kl {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = km
	if km != 0 {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	ad = z
	ae = E
	af = F
	ag = bA
	ah = bx
d:
	kn = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = aH
	if cz == 0 {
		goto u
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ko {
		goto u
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kp
	if kp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
u:
	if J == 0 {
		goto v
	}
	kq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kq {
		goto v
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kr
	if kr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ks {
		goto w
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kt
	if kt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	W = 0
	if af == W {
		eg = i
		eh = ad
		ei = ae
		ej = W
		ek = b
		el = W
		em = W
		en = ag
		eo = W
		ep = ah
		goto bO
	}
	cA = i
	cB = ad
	cC = ae
	cD = W
	cE = W
	cF = W
	cG = W
	a0 = af
	cH = ag
	cI = ah
x:
	ku = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ku {
		goto ak
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kv
	if kv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ak:
	eg = cA
	eh = cB
	ei = cC
	ej = cE
	ek = b
	el = cD
	em = cG
	en = cH
	eo = cF
	ep = cI
bO:
	bB = 0
	if eh == bB {
		bC = eg
		bD = ei
		bE = ej
		bF = ek
		bG = el
		bH = bB
		bI = em
		bJ = bB
		bK = en
		bL = eo
		bM = ep
		goto y
	}
	cJ = eg
	a1 = eh
	cK = ei
	cL = ej
	cM = ek
	cN = el
	cO = bB
	cP = em
	cQ = bB
	cR = en
	cS = eo
	cT = ep
z:
	kw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kw {
		goto al
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kx
	if kx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
al:
	bC = cJ
	bD = cK
	bE = cL
	bF = cM
	bG = cN
	bH = cO
	bI = cP
	bJ = cQ
	bK = cR
	bL = cS
	bM = cT
y:
	if bD == 0 {
		bN = bC
		bO = bE
		bP = bF
		bQ = bG
		bR = bH
		bS = bI
		ax = bJ
		bT = bK
		bU = bL
		bV = bM
		goto A
	}
	cU = bC
	cV = bD
	cW = bE
	cX = bF
	cY = bG
	cZ = bH
	c0 = bI
	c1 = bJ
	c2 = bK
	c3 = bL
	c4 = bM
bP:
	ky = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ky {
		bN = cU
		bO = cW
		bP = cX
		bQ = cY
		bR = cZ
		bS = c0
		ax = c1
		bT = c2
		bU = c3
		bV = c4
		goto A
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kz
	if kz != 0 {
		bN = cU
		bO = cW
		bP = cX
		bQ = cY
		bR = cZ
		bS = c0
		ax = c1
		bT = c2
		bU = c3
		bV = c4
		goto A
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	bN = cU
	bO = cW
	bP = cX
	bQ = cY
	bR = cZ
	bS = c0
	ax = c1
	bT = c2
	bU = c3
	bV = c4
A:
	if ax == 0 {
		goto B
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kA {
		goto B
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kB
	if kB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if bT == 0 {
		ay = bN
		az = bO
		aA = bP
		aB = bQ
		aC = bR
		aD = bS
		aE = bU
		aF = bV
		goto C
	}
	bW = bN
	bX = bO
	bY = bP
	bZ = bQ
	b0 = bR
	b1 = bS
	b2 = bT
	b3 = bU
	b4 = bV
am:
	kC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kC {
		ay = bW
		az = bX
		aA = bY
		aB = bZ
		aC = b0
		aD = b1
		aE = b3
		aF = b4
		goto C
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kD
	if kD != 0 {
		ay = bW
		az = bX
		aA = bY
		aB = bZ
		aC = b0
		aD = b1
		aE = b3
		aF = b4
		goto C
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	aD = b1
	aE = b3
	aF = b4
C:
	if aC == 0 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kE {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kF
	if kF != 0 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kG = ay
	kH = az
	kI = aA
	kJ = aB
	kK = aC
	kL = aD
	kM = aE
	kN = aF
bQ:
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
	l = kG
	n = kH
	o = kI
	p = kJ
	q = kL
	r = kM
	s = kN
a:
	kO = m.G1
	Fn1541(m, kO+83137, s, kO+1088)
	a = m.M
	b5 = l
	a2 = 0
	a3 = n
	ai = o
	a4 = p
	a5 = q
	a6 = r
an:
	if a4 == 0 {
		goto D
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kP {
		goto D
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kQ
	if kQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	if a3 == 0 {
		goto E
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kR {
		goto E
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kS
	if kS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	if a6 == 0 {
		goto F
	}
	kT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kT {
		goto F
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kU
	if kU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	if a5 == 0 {
		goto G
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kV {
		goto G
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kW
	if kW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
G:
	kX = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kX {
		goto ao
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kY
	if kY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ao:
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	if c5 == 0 {
		goto H
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kZ {
		goto H
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = k0
	if k0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+108))
	if c6 == 0 {
		b6 = a2
		b7 = ai
		goto i
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < k1 {
		b6 = a2
		b7 = ai
		goto i
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = k2
	if k2 != 0 {
		b6 = a2
		b7 = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	b6 = a2
	b7 = ai
	goto i
bR:
	eJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eJ + 1
bS:
	df = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < eK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = eK + 1
bT:
	lh = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	aH = al
	J = df
	K = lh
	goto ae
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eB + 1
bU:
	aj = b + 116
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	dd = lb
bV:
	al = *(*int32)(unsafe.Add(a, uint32(dd)))
	if al == 0 {
		goto bW
	}
	lc = m.G5
	if al != lc {
		goto bR
	}
bW:
	eC = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if eC != 0 {
		dd = eC
		goto bV
	}
	de = 0
	aH = de
	J = de
	K = de
	goto ae
ab:
	switch l2 + -1 {
	case 0:
		db = 0
		goto ap
	case 1:
		goto bX
	default:
		goto bw
	}
p:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ca == 0 {
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ew {
		goto h
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ex
	if ex != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto h
ac:
	k5 = m.G1
	k6 = Fn1588(m, l3, l1+l2<<2, b+112, b+104, l2, c7, k5+86927)
	a = m.M
	if k6 < 0 {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eu != 0 {
		da = eu
		goto bY
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ev {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ev + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	da = b8
bY:
	if l2 != 0 {
		i = da
		goto k
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k7 != 0 {
		i = da
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9 + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9 + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9 + 107070
	k8 = m.G16
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_Format(m, k9, b9+106450, b+80)
	a = m.M
	goto p
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	et = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = et + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	goto ac
bv:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < es {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = es + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	goto ad
ap:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ez = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ez {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ez + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	if db != 0 {
		i = db
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(er)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eA {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eA + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	i = cc
	goto k
bX:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ey {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ey + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	db = cb
	goto ap
bx:
	eD = aG + 8549
	goto by
bz:
	eE = 1
	goto bA
bB:
	eF = aG + 107070
	goto bC
g:
	if J == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e1 {
		goto J
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e2
	if e2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if K == 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e3 {
		goto K
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e4
	if e4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e5 + 1
b5:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	j = m.Env.PyObject_VectorcallMethod(m, lx, b+112, int32(-2147483647), cf)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto aq
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e7
	if e7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	if j != 0 {
		goto b6
	}
	cw = u
	cx = cf
	cy = 251
L:
	d2 = cw
	d3 = 0
	d4 = b
	d5 = cx
	d6 = cy
ar:
	jG = 0
	l = d2
	n = d3
	o = d4
	p = d5
	q = jG
	r = jG
	s = d6
	goto a
as:
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	u = eX
	goto g
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eR = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lm
	eS = b + 116
	ln = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[38])))
	lo = m.G33
	dg = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	if ln != dg {
		goto b7
	}
	eT = 24
b8:
	lr = m.G33
	eU = *(*int32)(unsafe.Add(a, uint32(lr+eT)))
	if eU == 0 {
		goto at
	}
	ls = m.G33
	lt = m.T0[eU].(func(*base.Module, int32, int32, int32, int32) int32)(m, ls, eS, -2147483646, 0)
	a = m.M
	a7 = lt
b9:
	if a7 != 0 {
		goto ca
	}
	d7 = 248
	goto bG
bF:
	eP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eP {
		u = i
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eQ
	if eQ == 0 {
		eX = i
		eY = ce
		goto as
	}
	u = i
	goto g
at:
	lu = m.G33
	lv = m.Env.PyObject_VectorcallDict(m, lu, eS, int32(-2147483646), int32(0))
	a = m.M
	a7 = lv
	goto b9
b7:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+85)))
	if lp&8 == 0 {
		goto at
	}
	lq = *(*int32)(unsafe.Add(a, uint32(dg)+28))
	eT = lq
	goto b8
ca:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(eV <= 1073741823) {
		u = a7
		goto g
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		u = a7
		goto g
	}
	eX = a7
	eY = i
	goto as
b6:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		goto au
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	fa = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[34])))
	dh = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[39])))
	lz = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ly, dh, lz)
	a = m.M
	if a8 == 0 {
		goto cb
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fb {
		am = a8
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fb + 1
	am = a8
av:
	fe = 0
	ff = m.Env.PySequence_Contains(m, am, j)
	a = m.M
	if fe <= ff {
		goto cc
	}
	jA = am
	jB = 255
cd:
	jC = j
	jD = jA
	jE = fe
	jF = jB
ce:
	aY = 0
	cU = jC
	cV = jD
	cW = aY
	cX = b
	cY = jE
	cZ = aY
	c0 = aY
	c1 = aY
	c2 = aY
	c3 = aY
	c4 = jF
	goto bP
aw:
	cw = j
	cx = cf
	cy = 255
	goto L
cb:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cf
	}
	lA = m.G20
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_GivenExceptionMatches(m, fc, lB)
	a = m.M
	if lC == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fd = Fn1543(m, dh)
	a = m.M
	if fd == 0 {
		goto aw
	}
	am = fd
	goto av
cc:
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fg {
		goto ax
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fh
	if fh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	if ff != 1 {
		goto cg
	}
	fi = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[34])))
	di = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[39])))
	lE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lD, di, lE)
	a = m.M
	if a9 == 0 {
		goto ch
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fj {
		G = a9
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fj + 1
	G = a9
ay:
	fm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+52))
	fo = *(*int32)(unsafe.Add(a, uint32(fm)+56))
	if fo == 0 {
		goto az
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp == 0 {
		goto az
	}
	lI = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, G, j)
	a = m.M
	aI = lI
aA:
	if aI != 0 {
		goto ci
	}
	jA = G
	jB = 256
	goto cd
aB:
	cw = j
	cx = 0
	cy = 256
	goto L
e:
	js = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ap
	if cv == 0 {
		goto M
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jt {
		goto M
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ju
	if ju != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
M:
	if w == 0 {
		goto N
	}
	jv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jv {
		goto N
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jw
	if jw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	jx = 0
	if v == jx {
		goto O
	}
	jy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jy {
		goto O
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jz
	if jz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bu = 0
	bC = j
	bD = aV
	bE = bu
	bF = b
	bG = aW
	bH = jx
	bI = bu
	bJ = bu
	bK = bu
	bL = bu
	bM = aX
	goto y
aC:
	aV = 0
	aW = I
	aX = jr
	goto e
aD:
	jr = 263
	goto aC
b:
	mu = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[40])))
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mv)+76))
	if gF == 0 {
		goto cj
	}
	mw = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, d, gE, c)
	a = m.M
	gG = mw
ck:
	dA = 0
	if dA <= gG {
		goto cl
	}
	d2 = c
	d3 = dA
	d4 = b
	d5 = e
	d6 = 264
	goto ar
P:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	c = dx
	e = dy
	goto b
cg:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(an)+92))
	dk = lM
cm:
	ao = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ao == 0 {
		goto cn
	}
	lN = m.G5
	if ao != lN {
		goto co
	}
cn:
	fu = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if fu != 0 {
		dk = fu
		goto cm
	}
	dl = 0
	ap = dl
	v = dl
	w = dl
cp:
	fx = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[34])))
	dn = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[41])))
	lQ = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lP, dn, lQ)
	a = m.M
	if ba == 0 {
		goto cq
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		H = ba
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fy + 1
	H = ba
aE:
	lU = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[42])))
	lV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if fC == 0 {
		goto cr
	}
	lW = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, H, fB)
	a = m.M
	L = lW
cs:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if L == 0 {
		goto ct
	}
	if 1073741823 < cg {
		goto aF
	}
	fD = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fD
	if fD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	lY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lZ = m.G32
	if lY == lZ {
		goto cu
	}
	bb = L
	fI = -2147483647
	aJ = 0
	fJ = aj
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	N = Fn1568(m, bb, fJ, fI)
	a = m.M
	if aJ == 0 {
		goto Q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fK {
		goto Q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fL
	if fL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		goto aG
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aG:
	if N == 0 {
		goto c
	}
	l4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[43])))
	l5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fP == 0 {
		goto cw
	}
	l6 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, N, fO)
	a = m.M
	I = l6
cx:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if I == 0 {
		goto cy
	}
	if 1073741823 < ch {
		goto aH
	}
	fQ = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	fR = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[34])))
	dq = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[39])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, l8, dq, l9)
	a = m.M
	if bc == 0 {
		goto cz
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fS {
		O = bc
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fS + 1
	O = bc
aI:
	md = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[44])))
	me = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if fW == 0 {
		goto cA
	}
	mf = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, O, fV)
	a = m.M
	P = mf
cB:
	fX = 263
	if P == 0 {
		aV = O
		aW = I
		aX = fX
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fY {
		goto aJ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fZ
	if fZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	mh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mi = m.G32
	if mh == mi {
		goto cC
	}
	f4 = -2147483646
	aK = 0
	bd = P
	f5 = aj
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	be = Fn1568(m, bd, f5, f4)
	a = m.M
	if aK == 0 {
		goto R
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f6 {
		goto R
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f7
	if f7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f8 {
		goto aK
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f9
	if f9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aK:
	if be == 0 {
		jr = fX
		goto aC
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	if w == 0 {
		goto S
	}
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto S
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gd
	if gd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if ap == 0 {
		goto T
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	if v == 0 {
		c = be
		e = I
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gg {
		c = be
		e = I
		goto b
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gh
	if gh == 0 {
		dx = be
		dy = I
		dz = v
		goto P
	}
	c = be
	e = I
	goto b
ch:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cE
	}
	lF = m.G20
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_GivenExceptionMatches(m, fk, lG)
	a = m.M
	if lH == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fl = Fn1543(m, di)
	a = m.M
	if fl == 0 {
		goto aB
	}
	G = fl
	goto ay
az:
	if fn == 0 {
		goto cF
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if lJ != 0 {
		lK = Fn1603(m, G, j)
		a = m.M
		aI = lK
		goto aA
	}
cF:
	lL = Fn1604(m, G, j)
	a = m.M
	aI = lL
	goto aA
ci:
	fq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fq {
		goto aM
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	if fr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fs {
		c = aI
		e = 0
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ft
	dj = 0
	if ft == dj {
		dx = aI
		dy = dj
		dz = j
		goto P
	}
	c = aI
	e = dj
	goto b
co:
	fv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fv {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fv + 1
cG:
	dm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fw + 1
cH:
	lO = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	v = lO
	w = dm
	goto cp
c:
	bf = *(*int32)(unsafe.Add(a, uint32(an)+88))
	mj = m.G52
	ci = 259
	cj = 0
	if bf != 0 {
		goto cI
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
cq:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cJ
	}
	lR = m.G20
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, fz, lS)
	a = m.M
	if lT == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fA = Fn1543(m, dn)
	a = m.M
	if fA == 0 {
		goto c
	}
	H = fA
	goto aE
cr:
	lX = m.Env.PyObject_GetAttr(m, H, fB)
	a = m.M
	L = lX
	goto cs
aN:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	goto c
cy:
	if 1073741823 < ch {
		goto c
	}
	gj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gj
	if gj != 0 {
		goto c
	}
	gk = N
	goto aN
ct:
	if 1073741823 < cg {
		goto c
	}
	gi = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gi
	if gi == 0 {
		gk = H
		goto aN
	}
	goto c
cu:
	do = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fE {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fE + 1
cK:
	fF = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fF + 1
cL:
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto aO
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	bb = do
	fI = 2
	aJ = dp
	fJ = b + 112
	goto cv
cw:
	l7 = m.Env.PyObject_GetAttr(m, N, fO)
	a = m.M
	I = l7
	goto cx
cz:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto cM
	}
	ma = m.G20
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, fT, mb)
	a = m.M
	if mc == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fU = Fn1543(m, dq)
	a = m.M
	if fU == 0 {
		goto aD
	}
	O = fU
	goto aI
cA:
	mg = m.Env.PyObject_GetAttr(m, O, fV)
	a = m.M
	P = mg
	goto cB
cC:
	dr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < f0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = f0 + 1
cN:
	f1 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < f1 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = f1 + 1
cO:
	f2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aP:
	f4 = 3
	aK = ds
	bd = dr
	f5 = b + 112
	goto cD
cI:
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	X = *(*int32)(unsafe.Add(a, uint32(mj)))
	if aq != X {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = 0
	cl = bf
cQ:
	gt = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gt {
		goto U
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gu
	if gu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
U:
	gv = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = ap
	if cm == 0 {
		goto V
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gw {
		goto V
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gx
	if gx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
V:
	if w == 0 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gy {
		goto W
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gz
	if gz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gA = 0
	if v != 0 {
		goto cR
	}
	c = j
	e = gA
	goto b
cP:
	mk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if gl&67108864 == 0 {
		goto cS
	}
	ml = Fn1605(m, aq, X)
	a = m.M
	dw = ml
aQ:
	gr = 0
	if dw == gr {
		aV = cj
		aW = gr
		aX = ci
		goto e
	}
	mt = *(*int32)(unsafe.Add(a, uint32(an)+88))
	ck = mt
aR:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = gs
	if ck == gs {
		goto U
	}
	cl = ck
	goto cQ
cS:
	mm = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+84))
	if -1 < mn {
		goto l
	}
	if -1 < gl {
		goto l
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if mo&1073741824 == 0 {
		goto l
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if mp&64 == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dt == 0 {
		goto cT
	}
	gm = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if 1 <= gm {
		goto cU
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
l:
	ms = m.Env.PyErr_GivenExceptionMatches(m, aq, X)
	a = m.M
	dw = ms
	goto aQ
cT:
	dv = aq
cV:
	if dv == 0 {
		goto cW
	}
	gq = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if gq != X {
		dv = gq
		goto cV
	}
	ck = bf
	goto aR
cU:
	du = dt + 16
	gn = gm
cX:
	mq = *(*int32)(unsafe.Add(a, uint32(du)))
	if mq == X {
		ck = bf
		goto aR
	}
	gp = gn + -1
	if gp != 0 {
		du = du + 4
		gn = gp
		goto cX
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
cW:
	mr = m.G23
	dw = base.B2i32(X == mr)
	goto aQ
cR:
	gB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(gB <= 1073741823) {
		c = j
		e = gA
		goto b
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gC
	gD = 0
	if gC != 0 {
		c = j
		e = gD
		goto b
	}
	dx = j
	dy = gD
	dz = v
	goto P
cj:
	mx = m.Env.PyObject_SetAttr(m, d, gE, c)
	a = m.M
	gG = mx
	goto ck
cl:
	gH = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[34])))
	dB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[45])))
	mz = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, my, dB, mz)
	a = m.M
	if bg == 0 {
		goto cY
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		Q = bg
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gI + 1
	Q = bg
aS:
	mD = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[44])))
	mE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gM == 0 {
		goto cZ
	}
	mF = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, Q, gL)
	a = m.M
	x = mF
c0:
	if x != 0 {
		goto c1
	}
	gN = 0
	jc = Q
	jd = gN
	je = gN
	jf = 268
c2:
	jg = jc
	jh = jd
	ji = je
	jj = 0
	jk = jf
c3:
	jl = jg
	jm = jh
	jn = ji
	jo = 0
	jp = jj
	jq = jk
c4:
	d1 = 0
	cJ = c
	a1 = jl
	cK = jm
	cL = d1
	cM = b
	cN = e
	cO = jn
	cP = d1
	cQ = jo
	cR = jp
	cS = d1
	cT = jq
	goto z
aT:
	d2 = c
	d3 = dA
	d4 = b
	d5 = e
	d6 = 268
	goto ar
cY:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto c5
	}
	mA = m.G20
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, gJ, mB)
	a = m.M
	if mC == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	gK = Fn1543(m, dB)
	a = m.M
	if gK == 0 {
		goto aT
	}
	Q = gK
	goto aS
cZ:
	mG = m.Env.PyObject_GetAttr(m, Q, gL)
	a = m.M
	x = mG
	goto c0
c1:
	gO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gO {
		goto aU
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gP
	if gP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	mH = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[40])))
	mI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gR == 0 {
		goto c6
	}
	mJ = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	R = mJ
c7:
	if R != 0 {
		goto c8
	}
	jC = c
	jD = x
	jE = e
	jF = 268
	goto ce
c6:
	mK = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	R = mK
	goto c7
c8:
	gS = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[34])))
	dC = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[46])))
	mM = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mL, dC, mM)
	a = m.M
	if bh == 0 {
		goto c9
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gT {
		bi = bh
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT + 1
	bi = bh
aV:
	gW = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[34])))
	dD = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[47])))
	mR = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, dD, mR)
	a = m.M
	if bj == 0 {
		goto da
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gX {
		cn = bj
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gX + 1
	cn = bj
aW:
	Y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Y != 0 {
		goto db
	}
	jl = R
	jm = x
	jn = bi
	jo = cn
	jp = 0
	jq = 269
	goto c4
aX:
	jc = R
	jd = x
	je = 0
	jf = 269
	goto c2
c9:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto dc
	}
	mN = m.G20
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gU, mO)
	a = m.M
	if mP == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	gV = Fn1543(m, dC)
	a = m.M
	if gV == 0 {
		goto aX
	}
	bi = gV
	goto aV
aY:
	jg = R
	jh = x
	ji = bi
	jj = 0
	jk = 269
	goto c3
da:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto dd
	}
	mS = m.G20
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, gY, mT)
	a = m.M
	if mU == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	gZ = Fn1543(m, dD)
	a = m.M
	if gZ == 0 {
		goto aY
	}
	cn = gZ
	goto aW
db:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bi
	mV = m.G5
	g0 = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < g0 {
		goto de
	}
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(mW))) = g0 + 1
de:
	mX = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mZ = m.G32
	if mY == mZ {
		goto df
	}
	bk = x
	g5 = -2147483646
	aL = 0
	g6 = aj
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	k = Fn1568(m, bk, g6, g5)
	a = m.M
	if aL == 0 {
		goto X
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g7 {
		goto X
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g8
	if g8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g9 {
		goto aZ
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ha
	if ha != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	hb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hb {
		goto a0
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hc
	if hc != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a0:
	hd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hd {
		goto a1
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = he
	if he != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a1:
	if k != 0 {
		goto dh
	}
	cw = c
	cx = e
	cy = 268
	goto L
df:
	dE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < g1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = g1 + 1
di:
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < g2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = g2 + 1
dj:
	g3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g3 {
		goto a2
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g4
	if g4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a2:
	bk = dE
	g5 = 3
	aL = dF
	g6 = b + 112
	goto dg
dh:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m0 = m.G13
	if hf == m0 {
		goto dk
	}
	m1 = m.G11
	if hf != m1 {
		goto dl
	}
	hg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hg != 3 {
		bl = hg
		goto a3
	}
	hh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	co = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hi {
		dG = hh
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hi + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dG = m2
dm:
	cp = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hj {
		hk = dG
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hj + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hk = m3
dn:
	dH = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(dH)))
	if hl <= 1073741823 {
		dK = dH
		ht = hl
		hu = co
		hv = cp
		goto a4
	}
	bm = dH
	bn = co
	bo = cp
a5:
	hw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hw {
		t = bm
		f = bn
		g = bo
		goto m
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hx
	if hx == 0 {
		hF = bm
		hG = bn
		hH = k
		hI = bo
		goto a6
	}
	t = bm
	f = bn
	g = bo
m:
	nh = m.G26
	if t == nh {
		goto a7
	}
	ni = m.G14
	if t == ni {
		goto a7
	}
	nj = m.G5
	if t != nj {
		goto do
	}
a7:
	nk = m.G26
	hK = base.B2i32(t == nk)
dp:
	if hK == 0 {
		goto dq
	}
	h = t
Y:
	np = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[48])))
	nq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(nq)+76))
	if hQ == 0 {
		goto dr
	}
	nr = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, d, hP, f)
	a = m.M
	hR = nr
ds:
	if 0 <= hR {
		goto dt
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 273
	goto a
n:
	ja = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ja {
		l = c
		n = aQ
		o = b
		p = e
		q = aS
		r = aT
		s = aU
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jb
	if jb != 0 {
		l = c
		n = aQ
		o = b
		p = e
		q = aS
		r = aT
		s = aU
		goto a
	}
	kG = c
	kH = aQ
	kI = b
	kJ = e
	kK = aR
	kL = aS
	kM = aT
	kN = aU
	goto bQ
Z:
	i9 = 0
	aQ = i9
	aR = k
	aS = dZ
	aT = i9
	aU = d0
	goto n
aa:
	i7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i7 {
		goto a8
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i8
	if i8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	on = Fn1607(m)
	a = m.M
	if on != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	oo = m.G1
	op = m.G34
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, oo+55352, b+64)
	a = m.M
du:
	cu = 0
	bC = c
	bD = aM
	bE = cu
	bF = b
	bG = e
	bH = 0
	bI = cu
	bJ = cu
	bK = dY
	bL = cu
	bM = 268
	goto y
a6:
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	t = hF
	f = hG
	g = hI
	goto m
dv:
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		goto a9
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hz
	if hz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a9:
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(nc)+112))
	aM = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aM != 0 {
		goto dw
	}
	hA = 0
	dW = nb + 29262
	dX = hA
	dY = hA
	goto aa
ba:
	dZ = 0
	d0 = 268
	goto Z
dl:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto dv
	}
	goto ba
a4:
	*(*int32)(unsafe.Add(a, uint32(dK))) = ht + 1
	bm = dK
	bn = hu
	bo = hv
	goto a5
dx:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = hq + 1
dy:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hr + 1
dz:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741824 <= hs {
		bm = dJ
		bn = cq
		bo = cr
		goto a5
	}
	dK = dJ
	ht = hs
	hu = cq
	hv = cr
	goto a4
a3:
	if bl < 4 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	m4 = m.G1
	m5 = m.G34
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, m4+106534, b+32)
	a = m.M
	goto ba
dk:
	hm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hm == 3 {
		goto dx
	}
	bl = hm
	goto a3
dA:
	dI = 0
	hn = 268
	if bl < dI {
		dZ = dI
		d0 = hn
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	ho = m.G1
	if bl == 1 {
		goto dB
	}
	hp = 29262
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ho + hp
	m8 = m.G34
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, ho+55352, b+48)
	a = m.M
	dZ = dI
	d0 = hn
	goto Z
dB:
	hp = 107070
	goto dC
dw:
	nd = m.G1
	aN = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aN == 0 {
		dW = nd + 107070
		dX = 1
		dY = 0
		goto aa
	}
	ne = m.G1
	bp = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bp == 0 {
		dW = ne + 29262
		dX = 2
		dY = aN
		goto aa
	}
	hB = 0
	nf = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ng = Fn1606(m, nf)
	a = m.M
	if !(hB <= ng) {
		hC = 0
		cA = c
		cB = bp
		cC = aM
		cD = e
		cE = hB
		cF = hC
		cG = hC
		a0 = y
		cH = aN
		cI = 268
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hD {
		t = bp
		f = aM
		g = aN
		goto m
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hE
	if hE != 0 {
		t = bp
		f = aM
		g = aN
		goto m
	}
	hF = bp
	hG = aM
	hH = y
	hI = aN
	goto a6
do:
	hJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= hJ {
		hK = hJ
		goto dp
	}
	l = c
	n = f
	o = b
	p = e
	q = t
	r = g
	s = 270
	goto a
dq:
	nl = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[40])))
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hM == 0 {
		goto dD
	}
	nn = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, d, hL)
	a = m.M
	bq = nn
dE:
	if bq != 0 {
		goto dF
	}
	l = c
	n = f
	o = b
	p = e
	q = t
	r = g
	s = 271
	goto a
dD:
	no = m.Env.PyObject_GetAttr(m, d, hL)
	a = m.M
	bq = no
	goto dE
dF:
	hN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hN {
		h = bq
		goto Y
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hO
	if hO != 0 {
		h = bq
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = bq
	goto Y
dr:
	ns = m.Env.PyObject_SetAttr(m, d, hP, f)
	a = m.M
	hR = ns
	goto ds
dt:
	nt = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[49])))
	nu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(nu)+76))
	if hT == 0 {
		goto dG
	}
	nv = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, d, hS, g)
	a = m.M
	hU = nv
dH:
	if 0 <= hU {
		goto dI
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 274
	goto a
dG:
	nw = m.Env.PyObject_SetAttr(m, d, hS, g)
	a = m.M
	hU = nw
	goto dH
dI:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[39])))
	Z = Fn1536(m, ny)
	a = m.M
	if Z == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 275
		goto a
	}
	nz = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[44])))
	nA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if hW == 0 {
		goto dJ
	}
	nB = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, Z, hV)
	a = m.M
	S = nB
dK:
	if S != 0 {
		goto dL
	}
	bW = c
	bX = f
	bY = b
	bZ = e
	b0 = 0
	b1 = h
	b2 = Z
	b3 = g
	b4 = 275
	goto am
dJ:
	nC = m.Env.PyObject_GetAttr(m, Z, hV)
	a = m.M
	S = nC
	goto dK
dL:
	hX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hX {
		goto bb
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hY
	if hY != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bb:
	nD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nE = m.G32
	if nD == nE {
		goto dM
	}
	dN = 0
	br = S
	h3 = -2147483646
	h4 = aj
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dN
	ar = Fn1568(m, br, h4, h3)
	a = m.M
	Fn1526(m, dN)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h5 {
		goto bc
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h6
	if h6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bc:
	if ar != 0 {
		goto dO
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 275
	goto a
dM:
	dL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hZ {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hZ + 1
dP:
	h0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < h0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = h0 + 1
dQ:
	h1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h1 {
		goto bd
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h2
	if h2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	dN = dM
	br = dL
	h3 = 3
	h4 = b + 112
	goto dN
dO:
	nF = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[50])))
	nG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(nG)+76))
	if h8 == 0 {
		goto dR
	}
	nH = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, d, h7, ar)
	a = m.M
	h9 = nH
dS:
	if 0 <= h9 {
		goto dT
	}
	aQ = f
	aR = ar
	aS = h
	aT = g
	aU = 275
	goto n
dR:
	nI = m.Env.PyObject_SetAttr(m, d, h7, ar)
	a = m.M
	h9 = nI
	goto dS
dT:
	ia = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ia {
		goto be
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ib
	if ib != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
be:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[51])))
	aa = Fn1536(m, nK)
	a = m.M
	if aa == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 278
		goto a
	}
	nL = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[44])))
	nM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	id = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if id == 0 {
		goto dU
	}
	nN = m.T0[id].(func(*base.Module, int32, int32) int32)(m, aa, ic)
	a = m.M
	B = nN
dV:
	if B != 0 {
		goto dW
	}
	i5 = aa
	i6 = 278
dX:
	ct = 0
	cJ = c
	a1 = i5
	cK = ct
	cL = f
	cM = b
	cN = e
	cO = ct
	cP = h
	cQ = ct
	cR = ct
	cS = g
	cT = i6
	goto z
dU:
	nO = m.Env.PyObject_GetAttr(m, aa, ic)
	a = m.M
	B = nO
	goto dV
dW:
	ie = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ie {
		goto bf
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ig
	if ig != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bf:
	nP = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[40])))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if ii == 0 {
		goto dY
	}
	nR = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, d, ih)
	a = m.M
	as = nR
dZ:
	if as != 0 {
		goto d0
	}
	bW = c
	bX = f
	bY = b
	bZ = e
	b0 = 0
	b1 = h
	b2 = B
	b3 = g
	b4 = 278
	goto am
dY:
	nS = m.Env.PyObject_GetAttr(m, d, ih)
	a = m.M
	as = nS
	goto dZ
d0:
	nT = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[40])))
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if ik == 0 {
		goto d1
	}
	nV = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, d, ij)
	a = m.M
	aO = nV
d2:
	if aO != 0 {
		goto d3
	}
	dO = 0
	cJ = c
	a1 = as
	cK = dO
	cL = f
	cM = b
	cN = e
	cO = dO
	cP = h
	cQ = dO
	cR = B
	cS = g
	cT = 279
	goto z
d1:
	nW = m.Env.PyObject_GetAttr(m, d, ij)
	a = m.M
	aO = nW
	goto d2
d3:
	nX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nY = m.G32
	if nX == nY {
		goto d4
	}
	ip = -2147483646
	bs = B
	iq = aj
	dR = 0
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	at = Fn1568(m, bs, iq, ip)
	a = m.M
	Fn1526(m, dR)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ir {
		goto bg
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = is
	if is != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bg:
	it = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < it {
		goto bh
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iu
	if iu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bh:
	iv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iv {
		goto bi
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iw
	if iw != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bi:
	if at != 0 {
		goto d6
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 278
	goto a
d4:
	dP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < il {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = il + 1
d7:
	im = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < im {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = im + 1
d8:
	in = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < in {
		goto bj
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = io
	if io != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bj:
	ip = 3
	bs = dP
	iq = b + 112
	dR = dQ
	goto d5
d6:
	nZ = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[52])))
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(n0)+76))
	if iy == 0 {
		goto d9
	}
	n1 = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, d, ix, at)
	a = m.M
	iz = n1
ea:
	if 0 <= iz {
		goto eb
	}
	aQ = f
	aR = at
	aS = h
	aT = g
	aU = 278
	goto n
d9:
	n2 = m.Env.PyObject_SetAttr(m, d, ix, at)
	a = m.M
	iz = n2
	goto ea
eb:
	iA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iA {
		goto bk
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iB
	if iB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bk:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[51])))
	ab = Fn1536(m, n4)
	a = m.M
	if ab == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 280
		goto a
	}
	n5 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[44])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if iD == 0 {
		goto ec
	}
	n7 = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, ab, iC)
	a = m.M
	C = n7
ed:
	if C != 0 {
		goto ee
	}
	dS = 0
	cA = c
	cB = dS
	cC = dS
	cD = e
	cE = f
	cF = g
	cG = h
	a0 = ab
	cH = dS
	cI = 280
	goto x
ec:
	n8 = m.Env.PyObject_GetAttr(m, ab, iC)
	a = m.M
	C = n8
	goto ed
ee:
	iE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iE {
		goto bl
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iF
	if iF != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bl:
	n9 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[50])))
	oa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if iH == 0 {
		goto ef
	}
	ob = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, d, iG)
	a = m.M
	au = ob
eg:
	if au != 0 {
		goto eh
	}
	i5 = C
	i6 = 280
	goto dX
ef:
	oc = m.Env.PyObject_GetAttr(m, d, iG)
	a = m.M
	au = oc
	goto eg
eh:
	od = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[50])))
	oe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if iJ == 0 {
		goto ei
	}
	of = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, d, iI)
	a = m.M
	aP = of
ej:
	if aP != 0 {
		goto ek
	}
	iK = 0
	cA = c
	cB = C
	cC = iK
	cD = e
	cE = f
	cF = g
	cG = h
	a0 = au
	cH = iK
	cI = 281
	goto x
ei:
	og = m.Env.PyObject_GetAttr(m, d, iI)
	a = m.M
	aP = og
	goto ej
ek:
	oh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oi = m.G32
	if oh == oi {
		goto el
	}
	bt = C
	iP = -2147483646
	dV = 0
	iQ = aj
em:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = Fn1568(m, bt, iQ, iP)
	a = m.M
	Fn1526(m, dV)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iR {
		goto bm
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iS
	if iS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	iT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iT {
		goto bn
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iU
	if iU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bn:
	iV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iV {
		goto bo
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iW
	if iW != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bo:
	if av != 0 {
		goto en
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 280
	goto a
el:
	dT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iL {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iL + 1
eo:
	iM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = iM + 1
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iN {
		goto bp
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iO
	if iO != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bp:
	bt = dT
	iP = 3
	dV = dU
	iQ = b + 112
	goto em
en:
	oj = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[53])))
	ok = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(ok)+76))
	if iY == 0 {
		goto eq
	}
	ol = m.T0[iY].(func(*base.Module, int32, int32, int32) int32)(m, d, iX, av)
	a = m.M
	iZ = ol
er:
	if 0 <= iZ {
		goto es
	}
	aQ = f
	aR = av
	aS = h
	aT = g
	aU = 280
	goto n
eq:
	om = m.Env.PyObject_SetAttr(m, d, iX, av)
	a = m.M
	iZ = om
	goto er
es:
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i0 {
		goto bq
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i1
	if i1 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bq:
	i2 = m.G5
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < i3 {
		b5 = c
		a2 = i2
		a3 = f
		ai = b
		a4 = e
		a5 = h
		a6 = g
		goto an
	}
	i4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i4))) = i3 + 1
	b5 = c
	a2 = i4
	a3 = f
	ai = b
	a4 = e
	a5 = h
	a6 = g
	goto an
j:
	ef = 0
	ad = ef
	ae = ef
	af = jI
	ag = ef
	ah = d7
	goto d
bH:
	ov = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if -1 < ow {
		goto o
	}
	if -1 < jJ {
		goto o
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if ox&1073741824 == 0 {
		goto o
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if oy&64 == 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if d8 == 0 {
		goto et
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if jK < 1 {
		goto j
	}
	jL = jK
	d9 = d8 + 16
eu:
	oz = *(*int32)(unsafe.Add(a, uint32(d9)))
	if oz == ac {
		goto r
	}
	jM = jL + -1
	if jM == 0 {
		goto j
	}
	jL = jM
	d9 = d9 + 4
	goto eu
o:
	oB = m.Env.PyErr_GivenExceptionMatches(m, aw, ac)
	a = m.M
	eb = oB
	goto ag
et:
	ea = aw
ev:
	if ea == 0 {
		goto ew
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ea)+128))
	if jN != ac {
		ea = jN
		goto ev
	}
	goto r
ew:
	oA = m.G23
	eb = base.B2i32(ac == oA)
	goto ag
bI:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jS {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jS + 1
ex:
	D = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	if D == 0 {
		goto br
	}
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jT + 1
br:
	jU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jU {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jU + 1
ey:
	jV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jV {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = jV + 1
ez:
	jW = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = z
	jX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jX {
		goto bs
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jY
	if jY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	if D == 0 {
		E = 0
		T = bv
		F = A
		goto f
	}
eA:
	jZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jZ {
		E = D
		T = bv
		F = A
		goto f
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j0
	if j0 != 0 {
		E = D
		T = bv
		F = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = D
	T = bv
	F = A
	goto f
bs:
	if D != 0 {
		goto eA
	}
	E = 0
	T = bv
	F = A
	goto f
bt:
	ad = z
	ae = E
	af = F
	ag = 0
	ah = 250
	goto d
bJ:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 == 0 {
		goto eB
	}
	oF = m.G20
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, j5, oG)
	a = m.M
	if oH == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	j6 = Fn1543(m, ec)
	a = m.M
	if j6 == 0 {
		goto bt
	}
	U = j6
	goto ah
bK:
	oL = m.Env.PyObject_GetAttr(m, U, j7)
	a = m.M
	V = oL
	goto bL
bM:
	ed = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(V)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < kb {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = kb + 1
eC:
	kc = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < kc {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = kc + 1
eD:
	kd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kd {
		goto bu
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ke
	if ke != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	by = ed
	kf = 2
	kg = b + 112
	aZ = ee
	goto bN
}
func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cr, c, ap, cs, Q, aq, aa, ar, ab, as, ct, cu, ac, at, ad, au int32
	var R, cv, cw, cx, cy, cz, av, ae, af, aw, cA, ax, ay, ag, t, u int32
	var cB, cC, cD, cE, az, b, aA, f, cF, cG, cH, cI, aB, aC, aD, aE int32
	var cJ, aF, cK, aG, cL, cM, q, aH, cN, ah, cO, E, aI, aJ, cP, cQ int32
	var cR, aK, v, aL, aM, aN, aO, cS, cT, aP, cU, aQ, cV, aR, cW, cX int32
	var w, cY, cZ, S, aS, aT, aU, aV, aW, aX, n, aY, c0, ai, c1, F int32
	var aZ, a0, c2, c3, c4, a1, k, c5, a2, c6, a3, c7, c8, h, a4, a5 int32
	var a6, c9, da, a7, a8, aj, a9, ba, bb, db, dc, bc, dd, bd, de, df int32
	var r, be, dg, ak, dh, G, bf, bg, di, dj, dk, bh, x, bi, bj, bk int32
	var bl, dl, dm, bm, bn, dn, bo, do, bp, dp, dq, y, dr, ds, T, bq int32
	var br, bs, bt, bu, bv, g, bw, bx, dt, du, s, by, bz, bA, bB, bC int32
	var dv, al, dw, H, bD, bE, dx, dy, dz, bF, bG, dA, bH, dB, bI, dC int32
	var dD, z, dE, dF, j, bJ, bK, bL, bM, bN, bO, bP, dG, dH, U, bQ int32
	var am, bR, bS, bT, bU, bV, o, bW, bX, l, dI, bY, dJ, bZ, dK, dL int32
	var i, b0, b1, b2, dM, dN, b3, b4, an, b5, b6, b7, A, B, C, b8 int32
	var b9, I, J, K, ca, cb, cc, cd, ce, d, e, cf, cg, ao, dO, D int32
	var L, N, ch, p, V, ci, cj, W, ck, cl, O, X, dP, dQ, dR, Y int32
	var cm, cn, Z, co, cp, cq, P int32
	var dS int64
	_, _ = cx, dR
	cr = m.G0
	c = cr - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ap = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cs
	dS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dS
	if l3 == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto t
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto u
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 72841
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R + 29262
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, R+106450, c)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Z == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cq = m.G1
	Fn1541(m, cq+72790, 413, cq+1088)
	a = m.M
	P = 0
e:
	m.G0 = c + 80
	return P
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Y == 0 {
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 72841
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 29262
	dP = m.G16
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, X+106450, c+32)
	a = m.M
	goto c
U:
	O = t + 2
	goto b
V:
	O = t + 3
	goto b
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 1
W:
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cF = m.G26
	if b == cF {
		goto v
	}
	cG = m.G14
	if b == cG {
		goto v
	}
	cH = m.G5
	if b != cH {
		goto X
	}
v:
	cI = m.G26
	aC = base.B2i32(b == cI)
Y:
	if aC != 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if aD <= 1073741823 {
		goto aa
	}
	p = b
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if V == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if W == 0 {
		P = p
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		P = p
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		P = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	P = p
	goto e
w:
	av = (2 - l2) & 3
	if av == 0 {
		ag = l2
		goto ab
	}
	ae = l2
	af = c + 72 + l2<<2
	aw = av
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if cA == 0 {
		O = ae
		goto b
	}
	ax = ae + 1
	ay = aw + -1
	if ay != 0 {
		ae = ax
		af = af + 4
		aw = ay
		goto ac
	}
	ag = ax
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = ag
	u = c + 72 + ag<<2
ad:
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if cB == 0 {
		O = t
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cC != 0 {
		goto ae
	}
	O = t + 1
	goto b
R:
	cy = m.G1
	cz = Fn1588(m, l3, aq, c+56, c+72, l2, Q, cy+72841)
	a = m.M
	if cz < 0 {
		goto c
	}
	goto w
t:
	if l2 != 2 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = au + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	goto f
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	ct = m.G1
	cu = Fn1588(m, l3, aq, c+56, c+72, l2, Q, ct+72841)
	a = m.M
	if cu < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
S:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto u
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cD == 0 {
		goto U
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cE == 0 {
		goto V
	}
	az = t + 4
	if az != 2 {
		t = az
		u = u + 16
		goto ad
	}
	goto f
h:
	if 1073741823 < N {
		p = D
		goto g
	}
	ch = N + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ch
	if ch != 0 {
		p = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = D
	goto g
x:
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	D = cg
	L = ao
	N = dO
	goto h
a:
	cf = m.G1
	Fn1541(m, cf+72790, d, cf+1088)
	a = m.M
	cg = 0
	ao = e
	goto x
X:
	aB = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto Y
	}
	d = 422
	e = b
	goto a
Z:
	cJ = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[49])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aG == 0 {
		goto aj
	}
	cL = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, f, aF)
	a = m.M
	q = cL
ak:
	if q != 0 {
		goto al
	}
	d = 424
	e = b
	goto a
aa:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	D = b
	L = b
	N = aE
	goto h
aj:
	cM = m.Env.PyObject_GetAttr(m, f, aF)
	a = m.M
	q = cM
	goto ak
al:
	aH = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[34])))
	ah = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[47])))
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ah, cO)
	a = m.M
	if E == 0 {
		goto am
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		v = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aI + 1
	v = E
y:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if q != v {
		goto an
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+87)))
	if cT&16 != 0 {
		goto ao
	}
	n = b
l:
	aY = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[34])))
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[56])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ai, c1)
	a = m.M
	if F == 0 {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		k = F
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ + 1
	k = F
B:
	c5 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[57])))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if a3 == 0 {
		goto aq
	}
	c7 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, k, a2)
	a = m.M
	h = c7
ar:
	if h != 0 {
		goto as
	}
	I = k
	J = 427
	K = n
C:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		d = J
		e = K
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		d = J
		e = K
		goto a
	}
	cc = I
	cd = J
	ce = K
at:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	d = cd
	e = ce
	goto a
am:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto au
	}
	cP = m.G20
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aJ, cQ)
	a = m.M
	if cR == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aK = Fn1543(m, ah)
	a = m.M
	if aK != 0 {
		v = aK
		goto y
	}
av:
	I = q
	J = 424
	K = b
	goto C
m:
	d = 427
	e = n
	goto a
an:
	dc = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[49])))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bd == 0 {
		goto aw
	}
	de = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, f, bc)
	a = m.M
	r = de
ax:
	if r != 0 {
		goto ay
	}
	d = 428
	e = b
	goto a
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 1
az:
	cU = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[50])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR == 0 {
		goto aA
	}
	cW = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, f, aQ)
	a = m.M
	w = cW
aB:
	if w != 0 {
		goto aC
	}
	I = b
	J = 426
	K = b
	goto C
aA:
	cX = m.Env.PyObject_GetAttr(m, f, aQ)
	a = m.M
	w = cX
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	S = m.Env.PyObject_VectorcallMethod(m, cZ, c+56, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if S == 0 {
		d = 426
		e = b
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		n = S
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		n = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	n = S
	goto l
ap:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aD
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, a0, c3)
	a = m.M
	if c4 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a1 = Fn1543(m, ai)
	a = m.M
	if a1 == 0 {
		goto m
	}
	k = a1
	goto B
aq:
	c8 = m.Env.PyObject_GetAttr(m, k, a2)
	a = m.M
	h = c8
	goto ar
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	a7 = m.Env.PyObject_VectorcallMethod(m, da, c+56, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto n
	}
	aj = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		ba = aj
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9
aF:
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if a7 == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	D = a7
	L = n
	N = db
	goto h
aw:
	df = m.Env.PyObject_GetAttr(m, f, bc)
	a = m.M
	r = df
	goto ax
ay:
	be = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[34])))
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[59])))
	dh = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ak, dh)
	a = m.M
	if G == 0 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		x = G
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	x = G
G:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+84))
	bm = dm & 268435456
	if r != x {
		goto aH
	}
	if bm != 0 {
		goto aI
	}
	g = b
o:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
aJ:
	bx = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	s = m.Env.PyObject_VectorcallMethod(m, du, c+56, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if s != 0 {
		goto aK
	}
	d = 437
	e = g
	goto a
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		d = B
		e = C
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		d = B
		e = C
		goto a
	}
	cc = A
	cd = B
	ce = C
	goto at
aG:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aL
	}
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bg, dj)
	a = m.M
	if dk == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bh = Fn1543(m, ak)
	a = m.M
	if bh != 0 {
		x = bh
		goto G
	}
aM:
	A = r
	B = 428
	C = b
	goto i
p:
	dI = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[62])))
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bZ == 0 {
		goto aN
	}
	dK = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, l, bY)
	a = m.M
	i = dK
aO:
	if i != 0 {
		goto aP
	}
	A = l
	B = 438
	C = s
	goto i
aH:
	if bm != 0 {
		goto aQ
	}
	o = b
q:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		p = o
		goto g
	}
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	D = o
	L = o
	N = bX
	goto h
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
aR:
	dn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[50])))
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bp == 0 {
		goto aS
	}
	dp = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, f, bo)
	a = m.M
	y = dp
aT:
	if y != 0 {
		goto aU
	}
	A = b
	B = 436
	C = b
	goto i
aS:
	dq = m.Env.PyObject_GetAttr(m, f, bo)
	a = m.M
	y = dq
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	T = m.Env.PyObject_VectorcallMethod(m, ds, c+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if T == 0 {
		d = 436
		e = b
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		g = T
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if bv != 0 {
		g = T
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = T
	goto o
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bC = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[34])))
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[56])))
	dw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dv, al, dw)
	a = m.M
	if H == 0 {
		goto aV
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		l = H
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	l = H
	goto p
aV:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto N
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bE, dy)
	a = m.M
	if dz != 0 {
		goto aW
	}
	d = 438
	e = s
	goto a
N:
	bF = Fn1543(m, al)
	a = m.M
	if bF != 0 {
		l = bF
		goto p
	}
	d = 438
	e = s
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aQ:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 1
aX:
	dA = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[50])))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bI == 0 {
		goto aY
	}
	dC = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, f, bH)
	a = m.M
	z = dC
aZ:
	if z != 0 {
		goto a0
	}
	A = b
	B = 441
	C = b
	goto i
aY:
	dD = m.Env.PyObject_GetAttr(m, f, bH)
	a = m.M
	z = dD
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	j = m.Env.PyObject_VectorcallMethod(m, dF, c+56, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
O:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	bN = 441
	if j == 0 {
		d = bN
		e = b
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bO + 1
a1:
	bP = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	U = m.Env.PyObject_VectorcallMethod(m, dH, c+56, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto r
	}
	am = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		bS = am
		goto a2
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR
a2:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if U == 0 {
		d = bN
		e = b
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bU {
		o = U
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	if bV != 0 {
		o = U
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	o = U
	goto q
aN:
	dL = m.Env.PyObject_GetAttr(m, l, bY)
	a = m.M
	i = dL
	goto aO
aP:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b2 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	b3 = m.Env.PyObject_VectorcallMethod(m, dN, c+56, int32(-2147483646), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto s
	}
	an = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		b6 = an
		goto a4
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5
a4:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if b3 != 0 {
		cg = b3
		ao = s
		goto x
	}
	d = 438
	e = s
	goto a
}
func Fn2727(m *base.Module, l0 int32) int32 {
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
	Fn2591(m, kj+5748, d4, kj+2886)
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
	kJ = m.G11
	if eg == kJ {
		goto bW
	}
	kK = m.G13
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
	kN = m.G11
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
	kW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[64])))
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
	kY = m.G26
	if N == kY {
		goto aQ
	}
	kZ = m.G14
	if N == kZ {
		goto aQ
	}
	k0 = m.G5
	if N != k0 {
		goto b2
	}
aQ:
	k1 = m.G26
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
	k2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[65])))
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
	k4 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[67])))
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
	k6 = m.G13
	if e0 == k6 {
		goto b7
	}
	k7 = m.G11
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
	lq = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lq
	af = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[69])))
	if af == fz {
		goto cg
	}
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fB + 1
ch:
	lr = m.G27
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
	ls = m.G11
	if fR == ls {
		goto ci
	}
	lt = m.G13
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
	lG = m.G11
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
	lL = m.G26
	if c == lL {
		goto a4
	}
	lM = m.G14
	if c == lM {
		goto a4
	}
	lN = m.G5
	if c != lN {
		goto cn
	}
a4:
	lO = m.G26
	gI = base.B2i32(c == lO)
co:
	if gI != 0 {
		goto cp
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lQ
	lR = m.G34
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	aN = Fn2583(m, lS, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn2567(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	gJ = 127
	if aN == bc {
		b3 = gJ
		b4 = bc
		goto W
	}
	dj = 0
	Fn2626(m, aN, dj, dj)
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[71])))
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
	nY = Fn2729(m)
	a = m.M
	if nY != 0 {
		Q = jX
		R = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d2
	nZ = m.G1
	n0 = m.G34
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_Format(m, n1, nZ+55352, b+48)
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
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kT
	kU = m.G34
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	a6 = Fn2583(m, kV, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	if a6 == bM {
		bN = bM
		goto aa
	}
	a7 = 0
	Fn2626(m, a6, a7, a7)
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
	kP = m.G15
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn2615(m, es, kQ)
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
	d2 = li + 29262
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
	lb = m.G34
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, la+106534, b+16)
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
	e9 = 29262
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e8 + e9
	le = m.G34
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, e8+55352, b+32)
	a = m.M
	Q = cX
	R = S
	goto a
cD:
	e9 = 107070
	goto cE
cy:
	fi = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fi
	lj = m.G1
	if fi == 0 {
		d1 = 1
		d2 = lj + 107070
		goto X
	}
	fj = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fj
	lk = m.G1
	if fj == 0 {
		d1 = 2
		d2 = lk + 29262
		goto X
	}
	fk = 0
	ll = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	lm = Fn2728(m, ll, 3)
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
	lu = m.G34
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
	lw = Fn2704(m, ag, Y)
	a = m.M
	c9 = lw
bc:
	if c9 == 0 {
		goto s
	}
ac:
	f5 = m.G1
	Fn2591(m, f5+5748, 118, f5+2886)
	a = m.M
	Fn2705(m, aM, b+92, b+88, b+80)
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
	lC = m.G23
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
	hM = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[73])))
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
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[74])))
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
	lI = m.G15
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = Fn2615(m, gB, lJ)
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
	me = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[75])))
	dt = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[76])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[77])))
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
	aQ = Fn2583(m, al, b6, b5)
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
	lT = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[79])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[80])))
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
	l6 = m.G26
	if V == l6 {
		goto bx
	}
	l7 = m.G14
	if V == l7 {
		goto bx
	}
	l8 = m.G5
	if V != l8 {
		goto c9
	}
bx:
	l9 = m.G26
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
	lY = m.G25
	if dm == lY {
		goto av
	}
	lZ = m.G27
	if dm != lZ {
		goto db
	}
	if w != ah {
		goto av
	}
	ai = 1
	goto b
db:
	l1 = m.G42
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
	mp = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[75])))
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[76])))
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
	mg = m.G20
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_GivenExceptionMatches(m, g3, mh)
	a = m.M
	if mi == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	du = Fn2594(m, dt)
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
	mr = m.G20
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
	dz = Fn2594(m, dy)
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
	mF = m.G23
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
	mL = m.G23
	if aU == mL {
		bg = cc
		goto m
	}
	goto l
cS:
	ic = m.G1
	Fn2591(m, ic+5748, 131, ic+2886)
	a = m.M
	Fn2705(m, aa, b+88, b+84, b+80)
	a = m.M
	bh = 0
	cg = 134
	y = Fn2708(m, c, bh, bh)
	a = m.M
	if y == bh {
		goto aA
	}
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mP = m.G27
	mQ = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[81])))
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
	mX = m.G25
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
	mT = m.G27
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
	m2 = m.G27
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
	m8 = m.G27
	m9 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[82])))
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
	ni = m.G27
	nj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[83])))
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
	nu = m.G27
	nv = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[84])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[75])))
	dS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[76])))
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
	iZ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[77])))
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
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[85])))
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
	ne = m.G27
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+48))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+8))
	nh = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, p, iu)
	a = m.M
	bi = nh
	goto v
dM:
	nb = m.G25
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
	np = m.G25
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
	nl = m.G27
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
	nx = m.G27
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
	nF = m.G20
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, iX, nG)
	a = m.M
	if nH == 0 {
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	iY = Fn2594(m, dS)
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
	nQ = Fn2583(m, bn, jc, jb)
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
	nT = m.G16
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+71406, b)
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
func Fn6990(m *base.Module, l0 int32) int32 {
	a := m.M
	var jc, b, jd, dd, je, jf, jg, de, df, b4, cs, dg, dh, di, dj, dk int32
	var dl, ct, jh, ji, jj, jk, cu, dm, cv, dn, jl, do, cw, jm, dp, jn int32
	var dq, dr, ds, dt, du, dv, dw, cx, ah, bj, dx, dy, cy, jo, jp, aZ int32
	var b5, aP, jq, jr, dz, dA, js, dB, dC, cz, bk, jt, ju, cA, b6, cB int32
	var cC, b7, b8, cD, b9, cE, cF, jv, jw, dD, dE, ca, jx, cb, dF, dG int32
	var jy, dH, dI, jz, a0, dJ, jA, dK, jB, dL, jC, dM, jD, dN, jE, dO int32
	var dP, dQ, cG, jF, jG, jH, dR, jI, dS, bl, dT, dU, dV, dW, jJ, jK int32
	var dX, jL, jM, cH, jN, dY, dZ, d0, d1, d2, jO, jP, jQ, cI, jR, jS int32
	var jT, jU, cJ, jV, jW, d3, jX, jY, jZ, j0, j1, j2, j3, j4, j5, d4 int32
	var j6, d5, j7, aQ, d6, j8, d7, a1, d8, j9, ka, kb, d9, ea, eb, ec int32
	var ed, kc, cK, kd, aR, ee, ke, ef, a2, eg, kf, kg, kh, eh, ei, ej int32
	var ek, cL, ki, kj, kk, av, el, em, cc, en, a3, eo, kl, km, kn, ep int32
	var eq, a4, er, ko, kp, kq, es, et, eu, ev, ew, kr, ex, ks, aS, ey int32
	var kt, ez, a5, eA, ku, kv, kw, eB, eC, eD, eE, eF, kx, eG, ky, aT int32
	var eH, kz, eI, a6, eJ, kA, kB, kC, eK, eL, eM, eN, eO, kD, eP, kE int32
	var aU, eQ, kF, eR, a7, eS, kG, kH, kI, eT, eU, eV, eW, eX, kJ, cM int32
	var kK, aV, eY, kL, eZ, a8, e0, kM, kN, kO, e1, e2, e3, e4, kP, kQ int32
	var a9, cN, e5, S, e6, e7, e8, A, cd, e9, fa, W, ce, fb, ba, fc int32
	var fd, kR, k, cO, fe, kS, kT, ff, fg, aw, fh, fi, kU, kV, kW, kX int32
	var kY, kZ, fj, k0, k1, fk, fl, fm, fn, an, fo, fp, k2, k3, k4, fq int32
	var fr, k5, k6, k7, fs, ft, k8, k9, la, fu, fv, lb, lc, ld, fw, fx int32
	var le, lf, lg, cP, bm, lh, li, lj, lk, ax, ll, bn, lm, ln, lo, fy int32
	var lp, lq, fz, fA, fB, fC, aF, fD, fE, lr, ls, lt, cQ, bo, lu, lv int32
	var lw, lx, ay, ly, bp, lz, lA, lB, fF, lC, lD, fG, fH, fI, fJ, az int32
	var fK, fL, lE, lF, lG, fM, fN, lH, lI, lJ, cR, bq, lK, lL, lM, lN int32
	var aA, lO, br, lP, lQ, lR, fO, lS, lT, fP, fQ, fR, fS, lU, lV, aW int32
	var lW, fT, fU, lX, lY, lZ, fV, fW, fX, fY, fZ, f0, f1, f2, l1, l2 int32
	var bb, T, cf, f3, f4, f5, cg, j, ch, f6, f7, f8, o, cS, cT, f9 int32
	var l3, l4, g, ga, l5, l6, gb, gc, gd, y, ao, B, ge, l7, l8, l9 int32
	var ma, gf, mb, mc, md, me, cU, mf, mg, mh, mi, X, gg, gh, mj, mk int32
	var ml, gi, gj, mm, mn, mo, gk, gl, mp, mq, mr, gm, gn, ms, mt, mu int32
	var cV, bs, mv, mw, mx, my, ap, mz, mA, gp, gq, gr, gs, gt, gu, mB int32
	var mC, mD, gv, mE, mF, gw, gx, gy, gz, bt, aq, gA, gB, mG, mH, mI int32
	var cW, gC, mJ, mK, mL, bu, mM, mN, mO, mP, aB, mQ, bv, mR, mS, mT int32
	var gD, mU, mV, gE, gF, gG, gH, mW, mX, aG, gI, mY, gJ, gK, gL, gM int32
	var mZ, m0, m1, gN, gO, gP, gQ, gR, gS, gT, gU, m2, m3, bc, U, cX int32
	var gV, gW, gX, ci, h, cY, gY, gZ, l, cZ, c0, g0, m4, m5, c, g1 int32
	var m6, m7, g2, g3, g4, w, C, g5, aC, m8, m9, na, nb, g6, nc, nd int32
	var ne, nf, c1, ng, nh, ni, nj, Y, g7, g8, nk, nl, nm, g9, ha, nn int32
	var no, np, hb, hc, nq, nr, ns, hd, he, nt, nu, nv, bw, nw, nx, ny int32
	var nz, ar, nA, nB, hf, hg, hh, hi, hj, hk, nC, nD, nE, hl, nF, nG int32
	var hm, hn, ho, hp, as, hq, c2, hr, nH, nI, nJ, hs, nK, nL, nM, bx int32
	var nN, nO, nP, nQ, aD, nR, by, nS, nT, nU, ht, nV, nW, hu, hv, hw int32
	var nX, nY, aH, nZ, hx, hy, hz, n0, n1, n2, hA, hB, hC, hD, hE, hF int32
	var hG, hH, n3, n4, bd, V, hI, hJ, hK, hL, cj, i, hM, hN, hO, n int32
	var hP, c3, hQ, n5, n6, d, n7, n8, hR, hS, x, D, ck, n9, oa, ob int32
	var oc, od, oe, of, og, oh, oi, oj, ok, Z, bz, hT, ol, om, on, hU int32
	var oo, op, oq, hV, or, os, ot, hW, ou, ov, ow, bA, hX, ox, oy, oz int32
	var oA, at, oB, oC, hY, hZ, h0, h1, h2, h3, oD, oE, oF, h4, oG, oH int32
	var h5, h6, h7, h8, au, h9, c4, ia, oI, oJ, oK, c5, ib, oL, oM, oN int32
	var bB, oO, oP, oQ, oR, aE, oS, bC, oT, oU, oV, ic, oW, oX, id, ie int32
	var ig, ih, oY, oZ, aI, o0, ii, ij, ik, il, o1, o2, o3, im, in, io int32
	var ip, iq, ir, is, it, be, iu, iv, o4, o5, o6, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, c6, iG, bf, bD, bE, bF, bG, bH, iH, bg, bh int32
	var bi, iI, aJ, aK, aL, aM, cl, aN, aO, iJ, iK, iL, cm, p, q, r int32
	var s, t, u, v, E, z, F, G, H, I, J, K, iM, iN, aa, ab int32
	var ac, ad, ae, af, ag, iO, iP, bI, bJ, bK, bL, bM, bN, L, N, O int32
	var P, Q, R, iQ, iR, bO, bP, bQ, bR, bS, ai, aj, ak, al, am, iS int32
	var iT, bT, bU, bV, bW, bX, bY, bZ, b0, iU, iV, b1, b2, b3, cn, co int32
	var cp, iW, iX, aX, aY, cq, iY, iZ, i0, c7, c8, i1, i2, o7, o8, o9 int32
	var c9, da, i3, i4, i5, i6, e, f, pa, i7, pb, pc, db, i8, cr, pd int32
	var i9, ja, pe, pf, pg, ph, pi, pj, jb, dc int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jl, ll, ly, lO, lW, mz, mA, mQ, mY, nA, nB, nR, nZ, oB, oC, oS
	_ = o0
	jc = m.G0
	b = jc - 256
	m.G0 = b
	jd = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[86])))
	if dd == 0 {
		goto aZ
	}
	if dd != l0 {
		goto a0
	}
	dc = 0
C:
	m.G0 = b + 256
	return dc
aZ:
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < de {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = de + 1
a1:
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[86]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[87]))) = b4
	cs = 0
	if b4 != 0 {
		goto a2
	}
	e = cs
	f = 1
a:
	pa = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[86])))
	if i7 == 0 {
		goto a3
	}
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[87])))
	if e^1|base.B2i32(pc == 0) != 0 {
		cr = i7
		goto a4
	}
	db = m.G1
	Fn7008(m, db+3782, f, db+808)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[86])))
	if i8 == 0 {
		goto h
	}
	cr = i8
a4:
	pd = m.G1
	*(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[86]))) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i9 {
		goto h
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ja
	if ja != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
h:
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[86])))
	if pj != 0 {
		goto a5
	}
	jb = -1
a6:
	dc = jb
	goto C
a0:
	je = m.G1
	jf = m.G6
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	m.Env.PyErr_SetString(m, jg, je+99551)
	a = m.M
	dc = -1
	goto C
a2:
	dg = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dg + 1
a7:
	dh = m.G1
	di = m.Env.PyImport_AddModuleRef(m, dh+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[88]))) = di
	if di == 0 {
		e = cs
		f = 1
		goto a
	}
	dj = m.G1
	dk = m.Env.PyImport_AddModuleRef(m, dj+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[89]))) = dk
	if dk == 0 {
		e = cs
		f = 1
		goto a
	}
	dl = 0
	ct = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[86])))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[88])))
	jj = m.Env.PyObject_SetAttrString(m, jh, ct+88218, ji)
	a = m.M
	if !(dl <= jj) {
		e = dl
		f = 1
		goto a
	}
	jk = m.G7
	cu = *(*int32)(unsafe.Add(a, uint32(jk)))
	if cu&-65536 == 51314688 {
		goto a8
	}
	dm = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cu) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cu)>>(uint(dm)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cv + 3787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv + 57751
	dn = b + 48
	jl = m.Env.PyOS_snprintf(m, dn, int32(200), cv+79204, b+dm)
	a = m.M
	do = 1
	cw = 0
	jm = m.Env.PyErr_WarnEx(m, cw, dn, do)
	a = m.M
	if jm < cw {
		e = cw
		f = do
		goto a
	}
a8:
	dp = 0
	jn = m.G1
	dq = m.Env.PyTuple_New(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[90]))) = dq
	if dq == 0 {
		e = dp
		f = 1
		goto a
	}
	dr = 0
	ds = m.G1
	dt = m.Env.PyBytes_FromStringAndSize(m, ds+107070, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[91]))) = dt
	if dt == 0 {
		e = dr
		f = 1
		goto a
	}
	du = 0
	dv = m.G1
	dw = m.Env.PyUnicode_FromStringAndSize(m, dv+107070, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[92]))) = dw
	if dw == 0 {
		e = du
		f = 1
		goto a
	}
	cx = 0
	ah = m.Env.PyBytes_FromStringAndSize(m, cx, int32(6421))
	a = m.M
	if ah == cx {
		e = cx
		f = 1
		goto a
	}
	bj = ah + 16
	dx = 0
	dy = dx
	cy = dx
a9:
	jo = m.G1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(jo+418464+cy))))
	aZ = dy
	b5 = jp | 65280
	aP = cy + 1
ba:
	if b5&1 == 0 {
		goto bb
	}
	jq = m.G1
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+418464+aP))))
	*(*uint8)(unsafe.Add(a, uint32(bj+aZ))) = uint8(jr)
	dz = 1
	b7 = aZ + dz
	b8 = aP + dz
bc:
	if 6421 <= uint32(b7) {
		goto bd
	}
	if b5&512 == 0 {
		dy = b7
		cy = b8
		goto a9
	}
	aZ = b7
	b5 = int32(uint32(b5) >> 1)
	aP = b8
	goto ba
bd:
	if b8 != 2202 {
		goto be
	}
	cD = 0
	b9 = cD
	cE = cD
	cF = cD
bf:
	jv = m.G1
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(jv+418048+b9))))
	dD = jw & 1023
	dE = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bj+cE, dD, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca
	if ca == dE {
		cb = ca
		goto D
	}
	if uint32(cF) < 21 {
		cb = ca
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cb = jx
D:
	if cb != 0 {
		goto bg
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	e = 0
	f = 1
	goto a
bb:
	dA = aP + 2
	js = m.G1
	dB = js + 418464 + aP
	dC = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	cz = dC & 255
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dB+1))))
	if dC <= -1 {
		goto bh
	}
	cA = dA
	b6 = bk
	cB = cz
E:
	cC = b6 + 3
	if cC == 0 {
		goto bi
	}
	base.MemoryCopy(m, bj+aZ, bj+(aZ-(cB+b6))+-3, cC)
bi:
	b7 = cC + aZ
	b8 = cA
	goto bc
bh:
	if !(base.I32_extend8_s(bk) < 0) {
		cA = dA
		b6 = bk & 31
		cB = bk<<2&384 + cz
		goto E
	}
	jt = m.G1
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(jt+418464+aP+2))))
	cA = aP + 3
	b6 = ju
	cB = bk<<7&16256 + cz
	goto E
F:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = i5
	f = i6
	goto a
be:
	o7 = m.G1
	o8 = m.G6
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	m.Env.PyErr_SetString(m, o9, o7+77708)
	a = m.M
	c9 = 1
	da = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i3 {
		e = da
		f = c9
		goto a
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i4
	if i4 != 0 {
		e = da
		f = c9
		goto a
	}
	i5 = da
	i6 = c9
	goto F
bj:
	jz = m.G1
	a0 = bj + dH
	dJ = m.Env.PyBytes_FromStringAndSize(m, a0, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[93]))) = dJ
	if dJ == 0 {
		goto k
	}
	jA = m.G1
	dK = m.Env.PyBytes_FromStringAndSize(m, a0+63, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[94]))) = dK
	if dK == 0 {
		goto k
	}
	jB = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, a0+127, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[95]))) = dL
	if dL == 0 {
		goto k
	}
	jC = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, a0+193, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[96]))) = dM
	if dM == 0 {
		goto k
	}
	jD = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, a0+234, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[97]))) = dN
	if dN == 0 {
		goto k
	}
	jE = m.G1
	dO = m.Env.PyBytes_FromStringAndSize(m, a0+266, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[98]))) = dO
	if dO == 0 {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dP {
		goto G
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dQ
	if dQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	cG = 156
bk:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF+968484+cG)))
	jH = m.Env.PyObject_Hash(m, jG)
	a = m.M
	if jH == -1 {
		goto t
	}
	dR = cG + 4
	if dR != 592 {
		cG = dR
		goto bk
	}
	jI = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jI
	dS = 1
	bl = m.Env.PyTuple_Pack(m, dS, b)
	a = m.M
	if bl == 0 {
		goto bl
	}
	dT = m.G1
	dU = Fn6991(m, 0, dT+819056, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[99]))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dV {
		dX = dU
		goto bm
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dW
	if dW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bn:
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[99])))
	dX = jK
bm:
	if dX != 0 {
		goto H
	}
bl:
	jL = m.Env.PyErr_Occurred(m)
	a = m.M
	if jL == 0 {
		goto H
	}
	e = dS
	f = 1
	goto a
bg:
	jy = m.G1
	*(*int32)(unsafe.Add(a, uint32(jy+968484+b9+156))) = cb
	dH = cE + dD
	dI = cF + 1
	if dI != 103 {
		b9 = b9 + 4
		cE = dH
		cF = dI
		goto bf
	}
	goto bj
k:
	c7 = 1
	c8 = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i1 {
		e = c8
		f = c7
		goto a
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i2
	if i2 == 0 {
		i5 = c8
		i6 = c7
		goto F
	}
	e = c8
	f = c7
	goto a
H:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		goto e
	}
	cH = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[99])))
	dY = 0
	dZ = Fn6991(m, jN, cH+819144, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[100]))) = dZ
	if dZ == dY {
		goto bo
	}
	d0 = m.G1
	d1 = 0
	d2 = Fn6991(m, d1, d0+819164, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[101]))) = d2
	if d2 != 0 {
		goto bp
	}
bo:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO != 0 {
		goto e
	}
bp:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[102])))
	if jQ == 0 {
		goto bq
	}
	cI = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[86])))
	jS = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[103])))
	jT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[104])))
	jU = m.Env.PyObject_SetAttr(m, jR, jS, jT)
	a = m.M
	if jU < 0 {
		goto e
	}
bq:
	cJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cJ == 0 {
		goto e
	}
	jV = m.G1
	jW = m.Env.PyDict_GetItemString(m, cJ, jV+3787)
	a = m.M
	if jW != 0 {
		goto br
	}
	d3 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[86])))
	jY = m.Env.PyDict_SetItemString(m, cJ, d3+3787, jX)
	a = m.M
	if jY < 0 {
		goto e
	}
br:
	jZ = Fn6992(m)
	a = m.M
	if jZ < 0 {
		goto e
	}
	j0 = Fn6993(m)
	a = m.M
	if j0 < 0 {
		goto e
	}
	j1 = Fn6994(m)
	a = m.M
	if j1 < 0 {
		goto e
	}
	j2 = Fn6995(m)
	a = m.M
	if j2 < 0 {
		goto e
	}
	j3 = Fn6996(m)
	a = m.M
	if j3 < 0 {
		goto e
	}
	j4 = Fn6997(m)
	a = m.M
	if j4 < 0 {
		goto e
	}
	j5 = Fn6998(m)
	a = m.M
	if j5 < 0 {
		goto e
	}
	d4 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j6
	d5 = 1
	j7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[106])))
	aQ = Fn6999(m, j7, b+48, d5)
	a = m.M
	if aQ != 0 {
		goto bs
	}
	e = d5
	f = 1
	goto a
e:
	i0 = 1
	e = i0
	f = i0
	goto a
bs:
	d6 = 1
	j8 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[105])))
	a1 = Fn7000(m, aQ, d7)
	a = m.M
	if a1 == 0 {
		aN = aQ
		aO = d6
		goto i
	}
	d8 = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[87])))
	kb = m.Env.PyDict_SetItem(m, ka, d7, a1)
	a = m.M
	if kb < d8 {
		aJ = aQ
		aK = d6
		aL = d8
		aM = a1
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d9 {
		goto I
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ea
	if ea != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
I:
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto J
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	ed = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kc
	cK = 1
	kd = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[108])))
	aR = Fn6999(m, kd, b+48, cK)
	a = m.M
	if aR != 0 {
		goto bt
	}
	e = cK
	f = 3
	goto a
n:
	cq = 1
	if aY == 0 {
		e = cq
		f = aX
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iY {
		e = cq
		f = aX
		goto a
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iZ
	if iZ != 0 {
		e = cq
		f = aX
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = cq
	f = aX
	goto a
K:
	iW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iW {
		aX = cn
		aY = co
		goto n
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iX
	if iX != 0 {
		aX = cn
		aY = co
		goto n
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	aX = cn
	aY = co
	goto n
o:
	if b3 == 0 {
		aX = b1
		aY = b2
		goto n
	}
	cn = b1
	co = b2
	cp = b3
	goto K
u:
	iU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iU {
		b1 = bX
		b2 = bY
		b3 = bZ
		goto o
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iV
	if iV != 0 {
		b1 = bX
		b2 = bY
		b3 = bZ
		goto o
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	b1 = bX
	b2 = bY
	b3 = bZ
	goto o
p:
	if bW == 0 {
		b1 = bT
		b2 = bU
		b3 = bV
		goto o
	}
	bX = bT
	bY = bU
	bZ = bV
	b0 = bW
	goto u
g:
	iS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iS {
		bT = ai
		bU = aj
		bV = ak
		bW = am
		goto p
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iT
	if iT != 0 {
		bT = ai
		bU = aj
		bV = ak
		bW = am
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bT = ai
	bU = aj
	bV = ak
	bW = am
	goto p
q:
	if bR == 0 {
		bT = bO
		bU = bP
		bV = bQ
		bW = bS
		goto p
	}
	ai = bO
	aj = bP
	ak = bQ
	al = bR
	am = bS
	goto g
d:
	iQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iQ {
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iR
	if iR != 0 {
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	goto q
r:
	if bI == 0 {
		bO = bJ
		bP = bK
		bQ = bL
		bR = bM
		bS = bN
		goto q
	}
	L = bI
	N = bJ
	O = bK
	P = bL
	Q = bM
	R = bN
	goto d
f:
	iO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iO {
		bI = aa
		bJ = ab
		bK = ac
		bL = ad
		bM = af
		bN = ag
		goto r
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iP
	if iP != 0 {
		bI = aa
		bJ = ab
		bK = ac
		bL = ad
		bM = af
		bN = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bI = aa
	bJ = ab
	bK = ac
	bL = ad
	bM = af
	bN = ag
	goto r
c:
	iM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iM {
		goto L
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iN
	if iN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if I == 0 {
		bI = E
		bJ = F
		bK = G
		bL = H
		bM = J
		bN = K
		goto r
	}
	aa = E
	ab = F
	ac = G
	ad = H
	ae = I
	af = J
	ag = K
	goto f
b:
	E = p
	z = q
	F = r
	G = s
	H = t
	I = 0
	J = u
	K = v
	goto c
M:
	cm = 0
	p = cm
	q = iJ
	r = iK
	s = iL
	t = cm
	u = cm
	v = cm
	goto b
i:
	iJ = aN
	iK = aO
	iL = 0
	goto M
j:
	cl = 0
	E = cl
	z = aJ
	F = aK
	G = aL
	H = cl
	I = aM
	J = cl
	K = cl
	goto c
bt:
	ee = 3
	ke = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[107])))
	a2 = Fn7000(m, aR, ef)
	a = m.M
	if a2 == 0 {
		aN = aR
		aO = ee
		goto i
	}
	eg = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[87])))
	kh = m.Env.PyDict_SetItem(m, kg, ef, a2)
	a = m.M
	if kh < eg {
		aJ = aR
		aK = ee
		aL = eg
		aM = a2
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eh {
		goto N
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ei
	if ei != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
N:
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ej {
		goto O
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ek
	if ek != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
O:
	cL = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[111])))
	av = Fn6999(m, kk, b+48, 2)
	a = m.M
	if av == 0 {
		e = cK
		f = 4
		goto a
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[110])))
	cc = 4
	en = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[109])))
	a3 = Fn7000(m, av, en)
	a = m.M
	if a3 == 0 {
		aN = av
		aO = cc
		goto i
	}
	eo = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[87])))
	kn = m.Env.PyDict_SetItem(m, km, en, a3)
	a = m.M
	if kn < eo {
		aJ = av
		aK = cc
		aL = eo
		aM = a3
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ep {
		goto P
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eq
	if eq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	a4 = Fn7000(m, av, em)
	a = m.M
	if a4 == 0 {
		aN = av
		aO = cc
		goto i
	}
	er = 0
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[87])))
	kq = m.Env.PyDict_SetItem(m, kp, em, a4)
	a = m.M
	if kq < er {
		aJ = av
		aK = cc
		aL = er
		aM = a4
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < es {
		goto Q
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = et
	if et != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Q:
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		goto R
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ev
	if ev != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	ew = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kr
	ex = 1
	ks = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[113])))
	aS = Fn6999(m, ks, b+48, ex)
	a = m.M
	if aS == 0 {
		e = ex
		f = 5
		goto a
	}
	ey = 5
	kt = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[112])))
	a5 = Fn7000(m, aS, ez)
	a = m.M
	if a5 == 0 {
		aN = aS
		aO = ey
		goto i
	}
	eA = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[87])))
	kw = m.Env.PyDict_SetItem(m, kv, ez, a5)
	a = m.M
	if kw < eA {
		aJ = aS
		aK = ey
		aL = eA
		aM = a5
		goto j
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
S:
	eD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
T:
	eF = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kx
	eG = 1
	ky = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[115])))
	aT = Fn6999(m, ky, b+48, eG)
	a = m.M
	if aT == 0 {
		e = eG
		f = 6
		goto a
	}
	eH = 6
	kz = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[114])))
	a6 = Fn7000(m, aT, eI)
	a = m.M
	if a6 == 0 {
		aN = aT
		aO = eH
		goto i
	}
	eJ = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[87])))
	kC = m.Env.PyDict_SetItem(m, kB, eI, a6)
	a = m.M
	if kC < eJ {
		aJ = aT
		aK = eH
		aL = eJ
		aM = a6
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eK {
		goto U
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eL
	if eL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
U:
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eM {
		goto V
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	if eN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	eO = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kD
	eP = 1
	kE = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[117])))
	aU = Fn6999(m, kE, b+48, eP)
	a = m.M
	if aU == 0 {
		e = eP
		f = 7
		goto a
	}
	eQ = 7
	kF = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[116])))
	a7 = Fn7000(m, aU, eR)
	a = m.M
	if a7 == 0 {
		aN = aU
		aO = eQ
		goto i
	}
	eS = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[87])))
	kI = m.Env.PyDict_SetItem(m, kH, eR, a7)
	a = m.M
	if kI < eS {
		aJ = aU
		aK = eQ
		aL = eS
		aM = a7
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eT {
		goto W
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU
	if eU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eV {
		goto X
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eW
	if eW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
X:
	eX = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kJ
	cM = 1
	kK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[119])))
	aV = Fn6999(m, kK, b+48, cM)
	a = m.M
	if aV == 0 {
		e = cM
		f = 8
		goto a
	}
	eY = 8
	kL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[118])))
	a8 = Fn7000(m, aV, eZ)
	a = m.M
	if a8 == 0 {
		aN = aV
		aO = eY
		goto i
	}
	e0 = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[87])))
	kO = m.Env.PyDict_SetItem(m, kN, eZ, a8)
	a = m.M
	if kO < e0 {
		aJ = aV
		aK = eY
		aL = e0
		aM = a8
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e1 {
		goto Y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e2
	if e2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Y:
	e3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e3 {
		goto Z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e4
	if e4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
Z:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[112])))
	a9 = Fn7001(m, kQ)
	a = m.M
	if a9 == 0 {
		e = cM
		f = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	cN = 0
	e5 = 11
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == cN {
		iJ = a9
		iK = e5
		iL = cN
		goto M
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e8 + 1
bu:
	A = Fn7002(m, S)
	a = m.M
	if A == 0 {
		cd = 0
		E = cd
		z = S
		F = e5
		G = cN
		H = cd
		I = S
		J = cd
		K = cd
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto ab
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fa
	if fa != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	W = Fn7003(m, A)
	a = m.M
	if W == 0 {
		ce = 0
		aa = A
		ab = 11
		ac = ce
		ad = ce
		ae = S
		af = ce
		ag = ce
		goto f
	}
	fb = 0
	ba = 11
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[120])))
	kR = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[121])))
	k = Fn7004(m, W, A, fd, fd, kR, fb)
	a = m.M
	if k == 0 {
		cO = 0
		E = A
		z = W
		F = ba
		G = fb
		H = cO
		I = S
		J = cO
		K = cO
		goto c
	}
	if A == S {
		goto bv
	}
	fe = 0
	kS = m.G1
	kT = m.Env.PyDict_SetItemString(m, k, kS+88550, S)
	a = m.M
	if kT < fe {
		bg = ba
		bh = fe
		bi = S
		goto l
	}
bv:
	ff = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		goto ad
	}
	fh = 0
	fi = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[122])))
	kV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[109])))
	kW = m.Env.PyDict_SetItem(m, aw, kU, kV)
	a = m.M
	if kW < fh {
		bg = ba
		bh = fh
		bi = aw
		goto l
	}
	kX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kY = m.G9
	kZ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[123])))
	if kX != kY {
		goto bw
	}
	k0 = m.Env.PyDict_SetItem(m, k, fj, aw)
	a = m.M
	fk = k0
bx:
	fl = 0
	if fk < fl {
		bg = ba
		bh = fl
		bi = aw
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fm {
		goto ae
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fn
	if fn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an != 0 {
		goto by
	}
	bD = A
	bE = W
	bF = 14
	bG = 0
	bH = k
s:
	iH = 0
	p = bD
	q = bE
	r = bF
	s = bG
	t = iH
	u = bH
	v = iH
	goto b
l:
	iI = 0
	E = A
	z = W
	F = bg
	G = bh
	H = iI
	I = bi
	J = k
	K = iI
	goto c
ad:
	bD = A
	bE = W
	bF = ba
	bG = 0
	bH = k
	goto s
bw:
	k1 = m.Env.PyObject_SetItem(m, k, fj, aw)
	a = m.M
	fk = k1
	goto bx
by:
	fo = 0
	fp = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[124])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[110])))
	k4 = m.Env.PyDict_SetItem(m, an, k2, k3)
	a = m.M
	if k4 < fo {
		bf = fo
		goto m
	}
	fq = 0
	fr = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[125])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[126])))
	k7 = m.Env.PyDict_SetItem(m, an, k5, k6)
	a = m.M
	if k7 < fq {
		bf = fq
		goto m
	}
	fs = 0
	ft = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[127])))
	k9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[128])))
	la = m.Env.PyDict_SetItem(m, an, k8, k9)
	a = m.M
	if la < fs {
		bf = fs
		goto m
	}
	fu = 0
	fv = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[129])))
	lc = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[128])))
	ld = m.Env.PyDict_SetItem(m, an, lb, lc)
	a = m.M
	if ld < fu {
		bf = fu
		goto m
	}
	fw = 0
	fx = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[130])))
	lf = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[131])))
	lg = m.Env.PyDict_SetItem(m, an, le, lf)
	a = m.M
	if lg < fw {
		bf = fw
		goto m
	}
	cP = 0
	bm = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[132])))
	li = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[121])))
	lj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
	lk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[133])))
	ax = Fn7005(m, bm+818912, cP, lh, li, lj, lk)
	a = m.M
	if ax == cP {
		bf = cP
		goto m
	}
	ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = an
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bn {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn + 1
	if bn == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	lm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ln = m.G9
	lo = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[134])))
	if lm != ln {
		goto bz
	}
	lp = m.Env.PyDict_SetItem(m, k, fy, ax)
	a = m.M
	fz = lp
bA:
	fA = 0
	if fA <= fz {
		goto bB
	}
	p = A
	q = W
	r = 14
	s = fA
	t = 0
	u = k
	v = ax
	goto b
m:
	bg = 14
	bh = bf
	bi = an
	goto l
bz:
	lq = m.Env.PyObject_SetItem(m, k, fy, ax)
	a = m.M
	fz = lq
	goto bA
bB:
	fB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fB {
		goto af
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fC
	if fC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
af:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		bD = A
		bE = W
		bF = 31
		bG = 0
		bH = k
		goto s
	}
	fD = 0
	fE = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[135])))
	ls = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[114])))
	lt = m.Env.PyDict_SetItem(m, aF, lr, ls)
	a = m.M
	if lt < fD {
		iG = fD
		goto ag
	}
	cQ = 0
	bo = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[136])))
	lv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[121])))
	lw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[87])))
	lx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[137])))
	ay = Fn7005(m, bo+818928, cQ, lu, lv, lw, lx)
	a = m.M
	if ay == cQ {
		iG = cQ
		goto ag
	}
	ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = aF
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
	if bp == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	lz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lA = m.G9
	lB = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[138])))
	if lz != lA {
		goto bC
	}
	lC = m.Env.PyDict_SetItem(m, k, fF, ay)
	a = m.M
	fG = lC
bD:
	fH = 0
	if fH <= fG {
		goto bE
	}
	bg = 31
	bh = fH
	bi = ay
	goto l
ag:
	p = A
	q = W
	r = 31
	s = iG
	t = 0
	u = k
	v = aF
	goto b
bC:
	lD = m.Env.PyObject_SetItem(m, k, fF, ay)
	a = m.M
	fG = lD
	goto bD
bE:
	fI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fI {
		goto ah
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fJ
	if fJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ah:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		bD = A
		bE = W
		bF = 47
		bG = 0
		bH = k
		goto s
	}
	fK = 0
	fL = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[139])))
	lF = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[128])))
	lG = m.Env.PyDict_SetItem(m, az, lE, lF)
	a = m.M
	if lG < fK {
		c6 = fK
		goto x
	}
	fM = 0
	fN = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[135])))
	lI = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[128])))
	lJ = m.Env.PyDict_SetItem(m, az, lH, lI)
	a = m.M
	if lJ < fM {
		c6 = fM
		goto x
	}
	cR = 0
	bq = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[140])))
	lL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[121])))
	lM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[87])))
	lN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[141])))
	aA = Fn7005(m, bq+818944, cR, lK, lL, lM, lN)
	a = m.M
	if aA == cR {
		c6 = cR
		goto x
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = az
	br = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < br {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = br + 1
	if br == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	lP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lQ = m.G9
	lR = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[142])))
	if lP != lQ {
		goto bF
	}
	lS = m.Env.PyDict_SetItem(m, k, fO, aA)
	a = m.M
	fP = lS
bG:
	fQ = 0
	if fQ <= fP {
		goto bH
	}
	p = A
	q = W
	r = 47
	s = fQ
	t = 0
	u = k
	v = aA
	goto b
x:
	bg = 47
	bh = c6
	bi = az
	goto l
bF:
	lT = m.Env.PyObject_SetItem(m, k, fO, aA)
	a = m.M
	fP = lT
	goto bG
bH:
	fR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ai:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[120])))
	aW = Fn7006(m, W, lV, A, k)
	a = m.M
	if aW == 0 {
		goto ad
	}
	lW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	fT = 0
	fU = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[87])))
	lY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[120])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aW)
	a = m.M
	if lZ < fT {
		iA = A
		iB = W
		iC = ba
		iD = fT
		iE = k
		iF = aW
		goto aj
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ak:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fX {
		goto al
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fY
	if fY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	fZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fZ {
		goto am
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f0
	if f0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f1 {
		goto an
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f2
	if f2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[120])))
	bb = Fn7001(m, l2)
	a = m.M
	if bb != 0 {
		goto bI
	}
	e = 1
	f = 55
	goto a
aj:
	p = iA
	q = iB
	r = iC
	s = iD
	t = 0
	u = iE
	v = iF
	goto b
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	T = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if T == 0 {
		cf = 0
		L = bb
		N = 55
		O = cf
		P = cf
		Q = cf
		R = cf
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f3 {
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f4
	if f4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ao:
	f5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f5 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = f5 + 1
bJ:
	cg = 55
	j = Fn7002(m, T)
	a = m.M
	if j == 0 {
		ch = 0
		p = T
		q = T
		r = cg
		s = ch
		t = ch
		u = ch
		v = ch
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f6 {
		goto ap
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f7
	if f7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	f8 = 0
	o = Fn7003(m, j)
	a = m.M
	if o == 0 {
		cS = 0
		p = cS
		q = T
		r = cg
		s = f8
		t = cS
		u = j
		v = cS
		goto b
	}
	cT = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[143])))
	l3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[121])))
	l4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[144])))
	g = Fn7004(m, o, j, f9, f9, l3, l4)
	a = m.M
	if g == 0 {
		bD = o
		bE = T
		bF = cg
		bG = f8
		bH = j
		goto s
	}
	if j == T {
		goto bK
	}
	ga = 0
	l5 = m.G1
	l6 = m.Env.PyDict_SetItemString(m, g, l5+88550, T)
	a = m.M
	if l6 < ga {
		iA = o
		iB = T
		iC = cg
		iD = ga
		iE = j
		iF = g
		goto aj
	}
bK:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto aq
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	gd = 0
	y = m.Env.PyList_New(m, gd)
	a = m.M
	if y == 0 {
		L = o
		N = 55
		O = gd
		P = 0
		Q = j
		R = g
		goto d
	}
	ao = 87
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		iy = ao
		goto ar
	}
	ge = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[129])))
	l9 = m.G5
	ma = m.Env.PyDict_SetItem(m, B, l8, l9)
	a = m.M
	if ge <= ma {
		goto bL
	}
	E = o
	z = y
	F = ao
	G = ge
	H = 0
	I = B
	J = j
	K = g
	goto c
ar:
	iz = 0
	p = o
	q = y
	r = iy
	s = iz
	t = iz
	u = j
	v = g
	goto b
bL:
	gf = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[127])))
	md = m.G5
	me = m.Env.PyDict_SetItem(m, B, mc, md)
	a = m.M
	if !(gf <= me) {
		E = o
		z = y
		F = ao
		G = gf
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	cU = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[130])))
	mh = m.G26
	mi = m.Env.PyDict_SetItem(m, B, mg, mh)
	a = m.M
	if !(cU <= mi) {
		E = o
		z = y
		F = ao
		G = cU
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		E = o
		z = y
		F = ao
		G = cU
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	gg = 0
	gh = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[125])))
	mk = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[145])))
	ml = m.Env.PyDict_SetItem(m, X, mj, mk)
	a = m.M
	if ml < gg {
		E = o
		z = y
		F = ao
		G = gg
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gi = 0
	gj = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[129])))
	mn = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[146])))
	mo = m.Env.PyDict_SetItem(m, X, mm, mn)
	a = m.M
	if mo < gi {
		E = o
		z = y
		F = ao
		G = gi
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gk = 0
	gl = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[127])))
	mq = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[147])))
	mr = m.Env.PyDict_SetItem(m, X, mp, mq)
	a = m.M
	if mr < gk {
		E = o
		z = y
		F = ao
		G = gk
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gm = 0
	gn = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[130])))
	mt = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[148])))
	mu = m.Env.PyDict_SetItem(m, X, ms, mt)
	a = m.M
	if mu < gm {
		E = o
		z = y
		F = ao
		G = gm
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	cV = 0
	bs = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[149])))
	mw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[121])))
	mx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[87])))
	my = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[150])))
	ap = Fn7005(m, bs+818960, cV, mv, mw, mx, my)
	a = m.M
	if ap == cV {
		E = o
		z = y
		F = ao
		G = cV
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	mA = m.Env.PyList_Append(m, y, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+68)) = B
	gp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gp + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = X
	gq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gq {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gq + 1
bN:
	gr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gr {
		goto as
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gs
	if gs != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	mB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mC = m.G9
	mD = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[134])))
	if mB != mC {
		goto bO
	}
	mE = m.Env.PyDict_SetItem(m, g, gv, ap)
	a = m.M
	gw = mE
bP:
	gx = 0
	if gx <= gw {
		goto bQ
	}
	p = o
	q = y
	r = ao
	s = ap
	t = gx
	u = j
	v = g
	goto b
bO:
	mF = m.Env.PyObject_SetItem(m, g, gv, ap)
	a = m.M
	gw = mF
	goto bP
bQ:
	gy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gy {
		goto au
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gz
	if gz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	bt = 142
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		iy = bt
		goto ar
	}
	gA = 0
	gB = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[151])))
	mH = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[116])))
	mI = m.Env.PyDict_SetItem(m, aq, mG, mH)
	a = m.M
	if mI < gA {
		p = o
		q = y
		r = bt
		s = aq
		t = gA
		u = j
		v = g
		goto b
	}
	cW = 0
	gC = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[135])))
	mK = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[128])))
	mL = m.Env.PyDict_SetItem(m, aq, mJ, mK)
	a = m.M
	if mL < cW {
		p = o
		q = y
		r = bt
		s = aq
		t = cW
		u = j
		v = g
		goto b
	}
	bu = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[152])))
	mN = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[121])))
	mO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[87])))
	mP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[153])))
	aB = Fn7005(m, bu+818976, 8, mM, mN, mO, mP)
	a = m.M
	if aB == 0 {
		p = o
		q = y
		r = bt
		s = aq
		t = cW
		u = j
		v = g
		goto b
	}
	mQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aq
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	if bv == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	mR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mS = m.G9
	mT = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[154])))
	if mR != mS {
		goto bR
	}
	mU = m.Env.PyDict_SetItem(m, g, gD, aB)
	a = m.M
	gE = mU
bS:
	gF = 0
	if gF <= gE {
		goto bT
	}
	p = o
	q = y
	r = bt
	s = gF
	t = aB
	u = j
	v = g
	goto b
bR:
	mV = m.Env.PyObject_SetItem(m, g, gD, aB)
	a = m.M
	gE = mV
	goto bS
bT:
	gG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
av:
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[143])))
	aG = Fn7006(m, o, mX, j, g)
	a = m.M
	if aG == 0 {
		gI = 0
		p = o
		q = y
		r = 55
		s = gI
		t = gI
		u = j
		v = g
		goto b
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	Fn7007(m, y, aG)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gJ {
		goto aw
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gK
	if gK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	gL = 0
	gM = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[87])))
	m0 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[143])))
	m1 = m.Env.PyDict_SetItem(m, mZ, m0, aG)
	a = m.M
	if !(gL <= m1) {
		L = o
		N = 55
		O = gL
		P = aG
		Q = j
		R = g
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gN {
		goto ax
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gO
	if gO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ax:
	gP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gP {
		goto ay
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gQ
	if gQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	gR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gR {
		goto az
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gS
	if gS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gT {
		goto aA
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gU
	if gU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[120])))
	bc = Fn7001(m, m3)
	a = m.M
	if bc == 0 {
		e = 1
		f = 147
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		cX = 0
		ai = 147
		aj = cX
		ak = cX
		al = bc
		am = cX
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gV {
		goto aB
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gW
	if gW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aB:
	gX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gX {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gX + 1
bU:
	ci = 147
	h = Fn7002(m, U)
	a = m.M
	if h == 0 {
		cY = 0
		L = U
		N = ci
		O = cY
		P = cY
		Q = U
		R = cY
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	l = Fn7003(m, h)
	a = m.M
	if l == 0 {
		cZ = 0
		L = U
		N = ci
		O = cZ
		P = cZ
		Q = cZ
		R = h
		goto d
	}
	c0 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[155])))
	m4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[121])))
	m5 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[156])))
	c = Fn7004(m, l, h, g0, g0, m4, m5)
	a = m.M
	if c == 0 {
		g1 = 0
		L = U
		N = ci
		O = g1
		P = g1
		Q = l
		R = h
		goto d
	}
	if h == U {
		goto bV
	}
	m6 = m.G1
	m7 = m.Env.PyDict_SetItemString(m, c, m6+88550, U)
	a = m.M
	if !(0 <= m7) {
		L = U
		N = ci
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
bV:
	g2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g2 {
		goto aD
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g3
	if g3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	g4 = 0
	w = m.Env.PyList_New(m, g4)
	a = m.M
	if w == 0 {
		ai = 147
		aj = g4
		ak = c
		al = l
		am = h
		goto g
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		L = w
		N = 179
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	g5 = 0
	aC = 179
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[129])))
	na = m.G5
	nb = m.Env.PyDict_SetItem(m, C, m9, na)
	a = m.M
	if nb < g5 {
		p = w
		q = C
		r = aC
		s = g5
		t = c
		u = l
		v = h
		goto b
	}
	g6 = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[127])))
	ne = m.G5
	nf = m.Env.PyDict_SetItem(m, C, nd, ne)
	a = m.M
	if nf < g6 {
		p = w
		q = C
		r = aC
		s = g6
		t = c
		u = l
		v = h
		goto b
	}
	c1 = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[130])))
	ni = m.G26
	nj = m.Env.PyDict_SetItem(m, C, nh, ni)
	a = m.M
	if nj < c1 {
		p = w
		q = C
		r = aC
		s = c1
		t = c
		u = l
		v = h
		goto b
	}
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		p = w
		q = C
		r = aC
		s = c1
		t = c
		u = l
		v = h
		goto b
	}
	g7 = 0
	g8 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[125])))
	nl = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[157])))
	nm = m.Env.PyDict_SetItem(m, Y, nk, nl)
	a = m.M
	if !(g7 <= nm) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = g7
		J = l
		K = h
		goto c
	}
	g9 = 0
	ha = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[129])))
	no = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[146])))
	np = m.Env.PyDict_SetItem(m, Y, nn, no)
	a = m.M
	if !(g9 <= np) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = g9
		J = l
		K = h
		goto c
	}
	hb = 0
	hc = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[127])))
	nr = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[147])))
	ns = m.Env.PyDict_SetItem(m, Y, nq, nr)
	a = m.M
	if !(hb <= ns) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = hb
		J = l
		K = h
		goto c
	}
	hd = 0
	he = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[130])))
	nu = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[158])))
	nv = m.Env.PyDict_SetItem(m, Y, nt, nu)
	a = m.M
	if !(hd <= nv) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = hd
		J = l
		K = h
		goto c
	}
	bw = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[159])))
	nx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[121])))
	ny = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[87])))
	nz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[160])))
	ar = Fn7005(m, bw+818992, 0, nw, nx, ny, nz)
	a = m.M
	if ar == 0 {
		p = w
		q = C
		r = aC
		s = Y
		t = c
		u = l
		v = h
		goto b
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	nB = m.Env.PyList_Append(m, w, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = C
	hf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hf {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hf + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = Y
	hg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hg + 1
bX:
	hh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hh {
		goto aE
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hi
	if hi != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	hj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hj {
		goto aF
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hk
	if hk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	nC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nD = m.G9
	nE = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[134])))
	if nC != nD {
		goto bY
	}
	nF = m.Env.PyDict_SetItem(m, c, hl, ar)
	a = m.M
	hm = nF
bZ:
	hn = 0
	if hn <= hm {
		goto b0
	}
	aa = w
	ab = 179
	ac = hn
	ad = c
	ae = ar
	af = l
	ag = h
	goto f
bY:
	nG = m.Env.PyObject_SetItem(m, c, hl, ar)
	a = m.M
	hm = nG
	goto bZ
b0:
	ho = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ho {
		goto aG
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hp
	if hp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		L = w
		N = 230
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	hq = 0
	c2 = 230
	hr = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[151])))
	nI = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[116])))
	nJ = m.Env.PyDict_SetItem(m, as, nH, nI)
	a = m.M
	if nJ < hq {
		aa = w
		ab = c2
		ac = hq
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	hs = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[135])))
	nL = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[128])))
	nM = m.Env.PyDict_SetItem(m, as, nK, nL)
	a = m.M
	if !(0 <= nM) {
		aa = w
		ab = c2
		ac = 0
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	bx = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[161])))
	nO = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[121])))
	nP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[87])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[162])))
	aD = Fn7005(m, bx+819008, 8, nN, nO, nP, nQ)
	a = m.M
	if aD == 0 {
		aa = w
		ab = c2
		ac = 0
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = as
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < by {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by + 1
	if by == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	nS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nT = m.G9
	nU = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[154])))
	if nS != nT {
		goto b1
	}
	nV = m.Env.PyDict_SetItem(m, c, ht, aD)
	a = m.M
	hu = nV
b2:
	if 0 <= hu {
		goto b3
	}
	L = w
	N = 230
	O = aD
	P = c
	Q = l
	R = h
	goto d
b1:
	nW = m.Env.PyObject_SetItem(m, c, ht, aD)
	a = m.M
	hu = nW
	goto b2
b3:
	hv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[155])))
	aH = Fn7006(m, l, nY, h, c)
	a = m.M
	if aH == 0 {
		L = w
		N = 147
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	nZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	Fn7007(m, w, aH)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hx {
		goto aI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hy
	if hy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aI:
	hz = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[87])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[155])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, aH)
	a = m.M
	if !(0 <= n2) {
		ai = 147
		aj = aH
		ak = c
		al = l
		am = h
		goto g
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hA {
		goto aJ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hB
	if hB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hC {
		goto aK
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hD
	if hD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	hE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hE {
		goto aL
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hF
	if hF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	hG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hG {
		goto aM
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hH
	if hH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[120])))
	bd = Fn7001(m, n4)
	a = m.M
	if bd == 0 {
		e = 1
		f = 235
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		hI = 0
		bX = 235
		bY = hI
		bZ = hI
		b0 = bd
		goto u
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aN:
	hL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hL {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hL + 1
b4:
	cj = 235
	i = Fn7002(m, V)
	a = m.M
	if i == 0 {
		hM = 0
		ai = cj
		aj = hM
		ak = hM
		al = V
		am = V
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hN {
		goto aO
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hO
	if hO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aO:
	n = Fn7003(m, i)
	a = m.M
	if n == 0 {
		hP = 0
		ai = cj
		aj = hP
		ak = i
		al = V
		am = hP
		goto g
	}
	c3 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[163])))
	n5 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[121])))
	n6 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[164])))
	d = Fn7004(m, n, i, hQ, hQ, n5, n6)
	a = m.M
	if d == 0 {
		ai = cj
		aj = 0
		ak = i
		al = V
		am = n
		goto g
	}
	if i == V {
		goto b5
	}
	n7 = m.G1
	n8 = m.Env.PyDict_SetItemString(m, d, n7+88550, V)
	a = m.M
	if n8 < 0 {
		ai = cj
		aj = d
		ak = i
		al = V
		am = n
		goto g
	}
b5:
	hR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	x = m.Env.PyList_New(m, int32(0))
	a = m.M
	if x == 0 {
		bX = 235
		bY = d
		bZ = i
		b0 = n
		goto u
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		ai = 267
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	ck = 267
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[129])))
	ob = m.G5
	oc = m.Env.PyDict_SetItem(m, D, oa, ob)
	a = m.M
	if oc < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[127])))
	of = m.G5
	og = m.Env.PyDict_SetItem(m, D, oe, of)
	a = m.M
	if og < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[130])))
	oj = m.G26
	ok = m.Env.PyDict_SetItem(m, D, oi, oj)
	a = m.M
	if ok < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	bz = 267
	hT = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[125])))
	om = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[165])))
	on = m.Env.PyDict_SetItem(m, Z, ol, om)
	a = m.M
	if on < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hU = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[129])))
	op = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[146])))
	oq = m.Env.PyDict_SetItem(m, Z, oo, op)
	a = m.M
	if oq < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hV = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[127])))
	os = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[147])))
	ot = m.Env.PyDict_SetItem(m, Z, or, os)
	a = m.M
	if ot < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hW = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[130])))
	ov = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[166])))
	ow = m.Env.PyDict_SetItem(m, Z, ou, ov)
	a = m.M
	if ow < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	bA = m.G1
	hX = 0
	ox = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[167])))
	oy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[121])))
	oz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[87])))
	oA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[168])))
	at = Fn7005(m, bA+819024, hX, ox, oy, oz, oA)
	a = m.M
	if at == hX {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	oB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	oC = m.Env.PyList_Append(m, x, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+68)) = D
	hY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hY {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hY + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = Z
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hZ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = hZ + 1
b7:
	h0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h0 {
		goto aQ
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h1
	if h1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h2 {
		goto aR
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h3
	if h3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	oD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oE = m.G9
	oF = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[134])))
	if oD != oE {
		goto b8
	}
	oG = m.Env.PyDict_SetItem(m, d, h4, at)
	a = m.M
	h5 = oG
b9:
	h6 = 0
	if h6 <= h5 {
		goto ca
	}
	p = h6
	q = at
	r = 267
	s = d
	t = i
	u = x
	v = n
	goto b
b8:
	oH = m.Env.PyObject_SetItem(m, d, h4, at)
	a = m.M
	h5 = oH
	goto b9
ca:
	h7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h7 {
		goto aS
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h8
	if h8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		ai = 318
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	h9 = 0
	c4 = 318
	ia = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[151])))
	oJ = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[116])))
	oK = m.Env.PyDict_SetItem(m, au, oI, oJ)
	a = m.M
	if oK < h9 {
		p = h9
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	c5 = 0
	ib = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[135])))
	oM = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[128])))
	oN = m.Env.PyDict_SetItem(m, au, oL, oM)
	a = m.M
	if oN < c5 {
		p = c5
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	bB = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[169])))
	oP = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[121])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[87])))
	oR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[170])))
	aE = Fn7005(m, bB+819040, 8, oO, oP, oQ, oR)
	a = m.M
	if aE == 0 {
		p = c5
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	oS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = au
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC + 1
	if bC == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	oT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oU = m.G9
	oV = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[154])))
	if oT != oU {
		goto cb
	}
	oW = m.Env.PyDict_SetItem(m, d, ic, aE)
	a = m.M
	id = oW
cc:
	ie = 0
	if ie <= id {
		goto cd
	}
	aa = ie
	ab = 318
	ac = d
	ad = i
	ae = aE
	af = x
	ag = n
	goto f
cb:
	oX = m.Env.PyObject_SetItem(m, d, ic, aE)
	a = m.M
	id = oX
	goto cc
cd:
	ig = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ig {
		goto aT
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ih
	if ih != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[163])))
	aI = Fn7006(m, n, oZ, i, d)
	a = m.M
	if aI == 0 {
		ai = 235
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	Fn7007(m, x, aI)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ii {
		goto aU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ij
	if ij != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aU:
	ik = 0
	il = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[87])))
	o2 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[163])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, aI)
	a = m.M
	if !(ik <= o3) {
		aa = ik
		ab = 235
		ac = d
		ad = i
		ae = aI
		af = 0
		ag = n
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < im {
		goto aV
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aV:
	io = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < io {
		goto aW
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ip
	if ip != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	iq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iq {
		goto aX
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ir
	if ir != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	is = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < is {
		goto aY
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = it
	if it != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		goto e
	}
	iu = 0
	iv = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[87])))
	o5 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[171])))
	o6 = m.Env.PyDict_SetItem(m, o4, o5, be)
	a = m.M
	if !(iu <= o6) {
		cn = 1
		co = iu
		cp = be
		goto K
	}
	iw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iw {
		goto h
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ix
	if ix != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto h
a3:
	pe = m.Env.PyErr_Occurred(m)
	a = m.M
	if pe != 0 {
		goto h
	}
	pf = m.G1
	pg = m.G3
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	m.Env.PyErr_SetString(m, ph, pf+3782)
	a = m.M
	goto h
a5:
	jb = 0
	goto a6
}
